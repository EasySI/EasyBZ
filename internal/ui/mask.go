package ui

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/EasySI/EasyBZ/internal/domain"
	"github.com/EasySI/EasyBZ/internal/media"
	"github.com/EasySI/EasyBZ/internal/store"
)

// maskAbsPath resolves a stored mask path (workspace-relative or absolute) to
// an absolute on-disk path.
func (u *UI) maskAbsPath(rel string) string {
	if rel == "" {
		return ""
	}
	if filepath.IsAbs(rel) {
		return rel
	}
	if u.sess == nil || u.sess.WS == nil {
		return ""
	}
	return filepath.Join(u.sess.WS.Root, filepath.FromSlash(rel))
}

// recordImageSize returns the image's pixel dimensions, falling back to the
// decoded bitmap when the record carries no size.
func (u *UI) recordImageSize(rec *domain.ImageRecord) (int, int) {
	if rec == nil {
		return 0, 0
	}
	if rec.Width > 0 && rec.Height > 0 {
		return rec.Width, rec.Height
	}
	if img, ok := u.imageOp(u.recImagePath(rec)); ok {
		return img.size.X, img.size.Y
	}
	return 0, 0
}

// loadMaskRGBA decodes a mask png into a writable RGBA buffer.
func loadMaskRGBA(path string) (*image.RGBA, error) {
	img, err := media.Decode(path)
	if err != nil {
		return nil, err
	}
	if rgba, ok := img.(*image.RGBA); ok {
		return rgba, nil
	}
	b := img.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), img, b.Min, draw.Src)
	return dst, nil
}

// saveMaskPNG writes buf to path atomically enough for this use (create then
// encode); a partial file is removed on error.
func saveMaskPNG(path string, buf *image.RGBA) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, buf); err != nil {
		f.Close()
		_ = os.Remove(path)
		return err
	}
	return f.Close()
}

// maskBrushRadius scales the brush with the image so strokes read the same on
// small and 4K inputs.
func maskBrushRadius(w, h int) int {
	m := min(w, h)
	r := m / 90
	if r < 6 {
		r = 6
	}
	if r > 48 {
		r = 48
	}
	return r
}

// paintMaskCircle paints a filled circle into buf, or clears it when erase.
func paintMaskCircle(buf *image.RGBA, cx, cy, r int, col color.NRGBA, erase bool) {
	if buf == nil || r <= 0 {
		return
	}
	b := buf.Bounds()
	x0, x1 := max(cx-r, 0), min(cx+r, b.Dx()-1)
	y0, y1 := max(cy-r, 0), min(cy+r, b.Dy()-1)
	// image.RGBA stores premultiplied alpha, so scale the colour by alpha.
	a := uint32(col.A)
	pr := uint8(uint32(col.R) * a / 255)
	pg := uint8(uint32(col.G) * a / 255)
	pb := uint8(uint32(col.B) * a / 255)
	rr := r * r
	for y := y0; y <= y1; y++ {
		dy := y - cy
		for x := x0; x <= x1; x++ {
			dx := x - cx
			if dx*dx+dy*dy > rr {
				continue
			}
			if erase {
				buf.SetRGBA(x, y, color.RGBA{})
			} else {
				buf.SetRGBA(x, y, color.RGBA{R: pr, G: pg, B: pb, A: col.A})
			}
		}
	}
}

// paintMaskLine joins two buffer points with overlapping brush dabs.
func paintMaskLine(buf *image.RGBA, x0, y0, x1, y1, r int, col color.NRGBA, erase bool) {
	dist := math.Hypot(float64(x1-x0), float64(y1-y0))
	steps := int(dist/float64(max(r/2, 1))) + 1
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		x := int(math.Round(float64(x0) + float64(x1-x0)*t))
		y := int(math.Round(float64(y0) + float64(y1-y0)*t))
		paintMaskCircle(buf, x, y, r, col, erase)
	}
}

// maskBoundsOf returns the inclusive bounding box of painted pixels.
func maskBoundsOf(buf *image.RGBA) (x0, y0, x1, y1 int, ok bool) {
	if buf == nil {
		return
	}
	b := buf.Bounds()
	x0, y0, x1, y1 = b.Dx(), b.Dy(), -1, -1
	for y := 0; y < b.Dy(); y++ {
		row := buf.Pix[y*buf.Stride : y*buf.Stride+b.Dx()*4]
		for x := 0; x < b.Dx(); x++ {
			if row[x*4+3] == 0 {
				continue
			}
			if x < x0 {
				x0 = x
			}
			if x > x1 {
				x1 = x
			}
			if y < y0 {
				y0 = y
			}
			if y > y1 {
				y1 = y
			}
		}
	}
	return x0, y0, x1, y1, x1 >= x0 && y1 >= y0
}

// startBrush begins a new mask stroke at ip.
func (u *UI) startBrush(rec *domain.ImageRecord, ip domain.Point) {
	iw, ih := u.recordImageSize(rec)
	if iw <= 0 || ih <= 0 {
		return
	}
	col := u.labelColor(u.currentLabelName())
	col.A = 0x90
	u.canvas.mask = maskState{
		active: true,
		buf:    image.NewRGBA(image.Rect(0, 0, iw, ih)),
		col:    col,
		label:  u.currentLabelName(),
		imgW:   iw, imgH: ih,
	}
	u.maskPaint(ip)
}

// startEraser begins thinning the topmost mask under ip.
func (u *UI) startEraser(rec *domain.ImageRecord, ip domain.Point) {
	iw, ih := u.recordImageSize(rec)
	if rec == nil || iw <= 0 || ih <= 0 {
		return
	}
	for i := len(rec.Annotations) - 1; i >= 0; i-- {
		a := &rec.Annotations[i]
		if a.Type != domain.ShapeMask {
			continue
		}
		abs := u.maskAbsPath(a.MaskPath)
		buf, err := loadMaskRGBA(abs)
		if err != nil {
			continue
		}
		bw, bh := buf.Bounds().Dx(), buf.Bounds().Dy()
		bx := int(math.Round(ip.X / float64(iw) * float64(bw)))
		by := int(math.Round(ip.Y / float64(ih) * float64(bh)))
		if bx < 0 || by < 0 || bx >= bw || by >= bh {
			continue
		}
		if buf.RGBAAt(bx, by).A == 0 {
			continue
		}
		u.pushUndo(rec.Annotations)
		u.selAnn = a.ID
		u.canvas.mask = maskState{
			active: true, erase: true, buf: buf, label: a.Label,
			targetID: a.ID, imgW: iw, imgH: ih,
			last: domain.Point{X: float64(bx), Y: float64(by)}, hasLast: true,
		}
		paintMaskCircle(buf, bx, by, maskBrushRadius(bw, bh), color.NRGBA{}, true)
		return
	}
}

// maskPaint extends the active stroke to ip.
func (u *UI) maskPaint(ip domain.Point) {
	m := &u.canvas.mask
	if !m.active || m.buf == nil || m.imgW <= 0 || m.imgH <= 0 {
		return
	}
	b := m.buf.Bounds()
	bx := int(math.Round(ip.X / float64(m.imgW) * float64(b.Dx())))
	by := int(math.Round(ip.Y / float64(m.imgH) * float64(b.Dy())))
	r := maskBrushRadius(b.Dx(), b.Dy())
	if m.hasLast {
		paintMaskLine(m.buf, int(m.last.X), int(m.last.Y), bx, by, r, m.col, m.erase)
	} else {
		paintMaskCircle(m.buf, bx, by, r, m.col, m.erase)
	}
	m.last = domain.Point{X: float64(bx), Y: float64(by)}
	m.hasLast = true
}

// cancelMask drops an in-progress stroke. An eraser stroke edits only the
// in-memory buffer until release, so nothing on disk changes.
func (u *UI) cancelMask() { u.canvas.mask = maskState{} }

// finishMask commits the active brush stroke as a new mask annotation, or
// rewrites (or removes) the target mask after an eraser stroke.
func (u *UI) finishMask(rec *domain.ImageRecord) {
	m := u.canvas.mask
	if !m.active || m.buf == nil || rec == nil || u.sess == nil {
		return
	}
	u.canvas.mask = maskState{}

	x0, y0, x1, y1, ok := maskBoundsOf(m.buf)
	if !ok {
		if m.erase {
			// The stroke cleared the last painted pixels: drop the annotation.
			// Its old bitmap is left on disk so undo can restore the reference.
			_ = u.sess.DeleteAnnotation(m.targetID)
			if u.selAnn == m.targetID {
				u.selAnn = ""
			}
		}
		return
	}
	bbox := []domain.Point{
		{X: float64(x0), Y: float64(y0)},
		{X: float64(x1 + 1), Y: float64(y1 + 1)},
	}
	name := fmt.Sprintf("%s-%d.png", store.ImageID(rec.Path), time.Now().UnixNano())
	rel := store.MasksDir + "/" + name
	abs := filepath.Join(u.sess.WS.Root, filepath.FromSlash(rel))
	if err := saveMaskPNG(abs, m.buf); err != nil {
		log.Printf("easybz: save mask: %v", err)
		return
	}

	if m.erase {
		// Point the annotation at the newly written bitmap rather than
		// overwriting the old one, so undo (which restores the previous
		// MaskPath) brings the pre-erase pixels back.
		for i := range rec.Annotations {
			a := &rec.Annotations[i]
			if a.ID != m.targetID {
				continue
			}
			a.Points = bbox
			a.MaskPath = rel
			a.UpdatedAt = time.Now().UTC()
			break
		}
		if err := u.sess.SaveCurrent(); err != nil {
			log.Printf("easybz: save current: %v", err)
		}
		return
	}

	ann := domain.NewAnnotation("", domain.ShapeMask, m.label, bbox)
	ann.MaskPath = rel
	u.commit(ann)
}
