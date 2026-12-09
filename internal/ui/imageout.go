package ui

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gioui.org/font"
	"gioui.org/io/clipboard"
	"gioui.org/layout"
	"golang.org/x/image/vector"

	"github.com/EasySI/EasyBZ/internal/domain"
	"github.com/EasySI/EasyBZ/internal/media"
	"github.com/EasySI/EasyBZ/internal/store"
)

// cropState tracks the interactive crop selection on the canvas.
type cropState struct {
	active   bool         // crop mode is on
	dragging bool         // a drag is in progress
	have     bool         // a valid region has been selected
	start    domain.Point // drag anchor, image pixels
	cur      domain.Point // current drag point, image pixels
	r        domain.Rect  // committed selection, image pixels
}

// startCrop enters crop mode for the current image, cancelling any in-progress
// drawing so the next drag selects a region instead of adding an annotation.
func (u *UI) startCrop() {
	if u.currentRecord() == nil {
		return
	}
	u.canvas.poly = nil
	u.canvas.drawing = false
	u.crop = cropState{active: true}
}

// applyCrop crops the original image to the selected region and saves it as a
// new image in the workspace.
func (u *UI) applyCrop() {
	rec := u.currentRecord()
	if rec == nil || !u.crop.have {
		return
	}
	img, err := media.Decode(u.recImagePath(rec))
	if err != nil {
		log.Printf("easybz: crop decode: %v", err)
		return
	}
	b := img.Bounds()
	sel := image.Rect(
		int(math.Round(u.crop.r.MinX)), int(math.Round(u.crop.r.MinY)),
		int(math.Round(u.crop.r.MaxX)), int(math.Round(u.crop.r.MaxY)),
	).Add(b.Min).Intersect(b)
	if sel.Empty() {
		return
	}
	out := image.NewRGBA(image.Rect(0, 0, sel.Dx(), sel.Dy()))
	draw.Draw(out, out.Bounds(), img, sel.Min, draw.Src)

	// Carry the original annotations into the cropped image so the boxes the
	// user drew remain visible (and can later be baked into the pixels).
	crop0 := domain.Rect{
		MinX: float64(sel.Min.X - b.Min.X), MinY: float64(sel.Min.Y - b.Min.Y),
		MaxX: float64(sel.Max.X - b.Min.X), MaxY: float64(sel.Max.Y - b.Min.Y),
	}
	anns := cropAnnotations(rec.Annotations, crop0)

	if dst := u.saveDerivedImage(out, anns); dst != "" {
		u.crop = cropState{}
		u.saved = savedImageInfo{path: dst}
		u.modal = ModalSaved
	}
}

// cropAnnotations translates every annotation into the cropped image's
// coordinate space and drops those that fall entirely outside the region.
// Raster masks are not translated and are omitted.
func cropAnnotations(anns []domain.Annotation, sel domain.Rect) []domain.Annotation {
	w, h := sel.Width(), sel.Height()
	clampF := func(v, lo, hi float64) float64 {
		if v < lo {
			return lo
		}
		if v > hi {
			return hi
		}
		return v
	}
	out := make([]domain.Annotation, 0, len(anns))
	for _, a := range anns {
		b := a.Bounds()
		if b.MaxX < sel.MinX || b.MinX > sel.MaxX || b.MaxY < sel.MinY || b.MinY > sel.MaxY {
			continue
		}
		switch a.Type {
		case domain.ShapeMask:
			continue
		case domain.ShapeRectangle:
			if len(a.Points) < 2 {
				continue
			}
			r := domain.NewRect(a.Points[0], a.Points[1])
			ix := domain.Rect{
				MinX: math.Max(r.MinX, sel.MinX), MinY: math.Max(r.MinY, sel.MinY),
				MaxX: math.Min(r.MaxX, sel.MaxX), MaxY: math.Min(r.MaxY, sel.MaxY),
			}
			if ix.Width() <= 0 || ix.Height() <= 0 {
				continue
			}
			a.Points = []domain.Point{
				{X: ix.MinX - sel.MinX, Y: ix.MinY - sel.MinY},
				{X: ix.MaxX - sel.MinX, Y: ix.MaxY - sel.MinY},
			}
		case domain.ShapeRotatedRect:
			if a.Center == nil {
				continue
			}
			c := domain.Point{
				X: clampF(a.Center.X-sel.MinX, 0, w),
				Y: clampF(a.Center.Y-sel.MinY, 0, h),
			}
			a.Center = &c
		default: // polygon, polyline, point
			pts := make([]domain.Point, len(a.Points))
			for i, p := range a.Points {
				pts[i] = domain.Point{
					X: clampF(p.X-sel.MinX, 0, w),
					Y: clampF(p.Y-sel.MinY, 0, h),
				}
			}
			a.Points = pts
		}
		out = append(out, a)
	}
	return out
}

// bakeCurrent flattens every annotation of the current image onto a copy of the
// image and saves it as a new image in the workspace.
func (u *UI) bakeCurrent() {
	rec := u.currentRecord()
	if rec == nil {
		return
	}
	img, err := media.Decode(u.recImagePath(rec))
	if err != nil {
		log.Printf("easybz: bake decode: %v", err)
		return
	}
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Bounds(), img, b.Min, draw.Src)
	u.drawAnnotationsRGBA(out, rec)

	u.saveDerivedImage(out, nil)
}

// saveDerivedImage encodes img as a PNG named after the current timestamp in
// the workspace images directory. The output is a derived export: it is
// recorded with Derived=true so it never appears in the project's image list,
// and the active image is left unchanged. It returns the absolute output path,
// or "" on failure.
func (u *UI) saveDerivedImage(img *image.RGBA, anns []domain.Annotation) string {
	if u.sess == nil || u.sess.WS == nil {
		return ""
	}
	dir := u.sess.WS.Dir(store.ImagesDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Printf("easybz: save image dir: %v", err)
		return ""
	}
	dst := uniqueImagePath(filepath.Join(dir, timestampImageName(time.Now())+".png"))

	f, err := os.Create(dst)
	if err != nil {
		log.Printf("easybz: create %s: %v", dst, err)
		return ""
	}
	encErr := png.Encode(f, img)
	closeErr := f.Close()
	if encErr != nil {
		log.Printf("easybz: encode %s: %v", dst, encErr)
		_ = os.Remove(dst)
		return ""
	}
	if closeErr != nil {
		log.Printf("easybz: close %s: %v", dst, closeErr)
		return ""
	}

	rel, err := filepath.Rel(u.sess.WS.Root, dst)
	if err != nil {
		rel = dst
	}
	rel = filepath.ToSlash(rel)

	rec := domain.NewImageRecord(rel, img.Bounds().Dx(), img.Bounds().Dy())
	rec.Annotations = anns
	rec.Derived = true
	if err := u.sess.WS.SaveRecord(rec); err != nil {
		log.Printf("easybz: save record: %v", err)
		return ""
	}
	return dst
}

// modalSaved shows where the just-cropped image was written.
func (u *UI) modalSaved(gtx layout.Context) layout.Dimensions {
	if u.saved.wantCopy {
		u.saved.wantCopy = false
		if u.saved.path != "" {
			gtx.Execute(clipboard.WriteCmd{Type: "application/text",
				Data: io.NopCloser(strings.NewReader(u.saved.path))})
			u.saved.copied = true
		}
	}
	body := modalBodyPad(func(gtx layout.Context) layout.Dimensions {
		children := make([]layout.FlexChild, 0, 6)
		children = append(children,
			rigid(u.notice(noticeGreen, "check", "裁剪完成，图片已保存到以下路径：")),
			gapH(12),
			rigid(func(gtx layout.Context) layout.Dimensions {
				return u.box(boxStyle{radius: 8, bg: u.pal.Panel2, border: u.pal.Border,
					padX: 12, padY: 12, fillX: true}, func(gtx layout.Context) layout.Dimensions {
					return u.text(11.5, font.Normal, u.pal.Text2, wrapPreview(u.saved.path, 62, 6))(gtx)
				})(gtx)
			}),
		)
		if u.saved.copied {
			children = append(children, gapH(10),
				rigid(u.notice(noticeBlue, "info", "路径已复制到剪贴板。")))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
	foot := u.footRow("该图片仅作为导出保存，不会出现在左侧列表",
		u.button("saved.copy", "复制路径", "fileText", btnSecondary, btnNormal,
			func() { u.saved.wantCopy = true; u.saved.copied = false }),
		u.button("saved.ok", "确定", "check", btnPrimary, btnNormal,
			func() { u.modal = ModalNone }),
	)
	return u.modalShell(720, 300, "check", "裁剪完成", "", body, foot)(gtx)
}

// timestampImageName builds a filesystem-safe name like 202612081855520245
// (local time to the second plus four fractional digits).
func timestampImageName(t time.Time) string {
	return t.Format("20060102150405") + fmt.Sprintf("%04d", t.Nanosecond()/100000)
}

// uniqueImagePath appends -1, -2, … before the extension until the name is free.
func uniqueImagePath(dst string) string {
	if _, err := os.Stat(dst); os.IsNotExist(err) {
		return dst
	}
	ext := filepath.Ext(dst)
	stem := strings.TrimSuffix(dst, ext)
	for i := 1; i < 100000; i++ {
		cand := fmt.Sprintf("%s-%d%s", stem, i, ext)
		if _, err := os.Stat(cand); os.IsNotExist(err) {
			return cand
		}
	}
	return dst
}

// ---------- annotation rasterisation ----------

// drawAnnotationsRGBA paints every annotation of rec onto dst at full image
// resolution. Coordinates are already in image pixels. Text labels are not
// rasterised; shapes keep their on-canvas colours and fills.
func (u *UI) drawAnnotationsRGBA(dst *image.RGBA, rec *domain.ImageRecord) {
	// Scale mark weight with the image so boxes read clearly on 4K inputs too.
	minDim := math.Min(float64(dst.Bounds().Dx()), float64(dst.Bounds().Dy()))
	sw := math.Max(3, math.Min(8, minDim/300))
	for i := range rec.Annotations {
		a := rec.Annotations[i]
		col := u.labelColor(a.Label)
		switch a.Type {
		case domain.ShapeRectangle:
			if len(a.Points) < 2 {
				continue
			}
			pts := rectPoints(domain.NewRect(a.Points[0], a.Points[1]))
			fillPolyRGBA(dst, pts, withA(col, 0x33))
			strokePolyRGBA(dst, pts, true, sw, col)
		case domain.ShapeRotatedRect:
			if a.Center == nil || a.Size == nil {
				continue
			}
			pts := rotatedCorners(a)
			fillPolyRGBA(dst, pts, withA(col, 0x33))
			strokePolyRGBA(dst, pts, true, sw, col)
		case domain.ShapePolygon, domain.ShapePolyline:
			if len(a.Points) < 2 {
				continue
			}
			if a.Type == domain.ShapePolygon && len(a.Points) >= 3 {
				fillPolyRGBA(dst, a.Points, withA(col, 0x40))
			}
			strokePolyRGBA(dst, a.Points, a.Type == domain.ShapePolygon, sw, col)
		case domain.ShapePoint:
			if len(a.Points) == 0 {
				continue
			}
			p := a.Points[0]
			r := math.Max(6, sw*2)
			fillCircleRGBA(dst, p.X, p.Y, r, withA(col, 0x33))
			fillCircleRGBA(dst, p.X, p.Y, r*0.6, col)
		case domain.ShapeMask:
			// Composite the coloured mask bitmap over the image, then outline its
			// bounding box so the region is legible even where the fill is light.
			if abs := u.maskAbsPath(a.MaskPath); abs != "" {
				if m, err := media.Decode(abs); err == nil {
					draw.Draw(dst, dst.Bounds(), m, m.Bounds().Min, draw.Over)
				}
			}
			b := a.Bounds()
			if b.Width() > 0 && b.Height() > 0 {
				strokePolyRGBA(dst, rectPoints(b), true, sw, col)
			}
		}
	}
}

func rectPoints(r domain.Rect) []domain.Point {
	return []domain.Point{
		{X: r.MinX, Y: r.MinY},
		{X: r.MaxX, Y: r.MinY},
		{X: r.MaxX, Y: r.MaxY},
		{X: r.MinX, Y: r.MaxY},
	}
}

// fillPolyRGBA fills a closed polygon with anti-aliased coverage.
func fillPolyRGBA(dst *image.RGBA, pts []domain.Point, col color.NRGBA) {
	if len(pts) < 2 {
		return
	}
	w, h := dst.Bounds().Dx(), dst.Bounds().Dy()
	z := vector.NewRasterizer(w, h)
	z.MoveTo(float32(pts[0].X), float32(pts[0].Y))
	for _, p := range pts[1:] {
		z.LineTo(float32(p.X), float32(p.Y))
	}
	z.ClosePath()
	z.Draw(dst, dst.Bounds(), image.NewUniform(col), image.Point{})
}

// strokePolyRGBA draws a polyline with the given width by filling a quad per
// segment. closed joins the last point back to the first.
func strokePolyRGBA(dst *image.RGBA, pts []domain.Point, closed bool, width float64, col color.NRGBA) {
	if len(pts) < 2 || width <= 0 {
		return
	}
	w, h := dst.Bounds().Dx(), dst.Bounds().Dy()
	z := vector.NewRasterizer(w, h)
	half := width / 2
	seg := func(a, b domain.Point) {
		dx, dy := b.X-a.X, b.Y-a.Y
		l := math.Hypot(dx, dy)
		if l == 0 {
			return
		}
		nx, ny := -dy/l*half, dx/l*half
		z.MoveTo(float32(a.X+nx), float32(a.Y+ny))
		z.LineTo(float32(b.X+nx), float32(b.Y+ny))
		z.LineTo(float32(b.X-nx), float32(b.Y-ny))
		z.LineTo(float32(a.X-nx), float32(a.Y-ny))
		z.ClosePath()
	}
	for i := 0; i+1 < len(pts); i++ {
		seg(pts[i], pts[i+1])
	}
	if closed {
		seg(pts[len(pts)-1], pts[0])
	}
	z.Draw(dst, dst.Bounds(), image.NewUniform(col), image.Point{})
}

// fillCircleRGBA fills a circle approximated by a 40-gon.
func fillCircleRGBA(dst *image.RGBA, cx, cy, r float64, col color.NRGBA) {
	if r <= 0 {
		return
	}
	const n = 40
	w, h := dst.Bounds().Dx(), dst.Bounds().Dy()
	z := vector.NewRasterizer(w, h)
	for i := 0; i < n; i++ {
		ang := 2 * math.Pi * float64(i) / n
		x := float32(cx + r*math.Cos(ang))
		y := float32(cy + r*math.Sin(ang))
		if i == 0 {
			z.MoveTo(x, y)
		} else {
			z.LineTo(x, y)
		}
	}
	z.ClosePath()
	z.Draw(dst, dst.Bounds(), image.NewUniform(col), image.Point{})
}

// ---------- crop overlay + bar ----------

// drawCropOverlay darkens the area outside the crop selection and outlines it.
// It must be drawn inside the image frame's coordinate space.
func (u *UI) drawCropOverlay(gtx layout.Context, rec *domain.ImageRecord, fw, fh int) {
	if !u.crop.active {
		return
	}
	var r domain.Rect
	switch {
	case u.crop.dragging:
		r = domain.NewRect(u.crop.start, u.crop.cur)
	case u.crop.have:
		r = u.crop.r
	default:
		return
	}
	sel := u.frameRect(rec, fw, fh, r).Intersect(image.Rect(0, 0, fw, fh))
	if sel.Empty() {
		return
	}
	mask := withA(u.pal.Black, 0x8c)
	paintFillRect(gtx, image.Rect(0, 0, fw, sel.Min.Y), mask)
	paintFillRect(gtx, image.Rect(0, sel.Max.Y, fw, fh), mask)
	paintFillRect(gtx, image.Rect(0, sel.Min.Y, sel.Min.X, sel.Max.Y), mask)
	paintFillRect(gtx, image.Rect(sel.Max.X, sel.Min.Y, fw, sel.Max.Y), mask)
	outlineRect(gtx, sel, 2, u.pal.White)
	// Third-rule guides inside the selection.
	third := func(a, b int) int { return a + (b-a)/3 }
	paintFillRect(gtx, image.Rect(third(sel.Min.X, sel.Max.X), sel.Min.Y, third(sel.Min.X, sel.Max.X)+1, sel.Max.Y), withA(u.pal.White, 0x55))
	paintFillRect(gtx, image.Rect(2*third(sel.Min.X, sel.Max.X)-sel.Min.X, sel.Min.Y, 2*third(sel.Min.X, sel.Max.X)-sel.Min.X+1, sel.Max.Y), withA(u.pal.White, 0x55))
	paintFillRect(gtx, image.Rect(sel.Min.X, third(sel.Min.Y, sel.Max.Y), sel.Max.X, third(sel.Min.Y, sel.Max.Y)+1), withA(u.pal.White, 0x55))
	paintFillRect(gtx, image.Rect(sel.Min.X, 2*third(sel.Min.Y, sel.Max.Y)-sel.Min.Y, sel.Max.X, 2*third(sel.Min.Y, sel.Max.Y)-sel.Min.Y+1), withA(u.pal.White, 0x55))
}

// cropBar is the floating confirm/cancel strip shown while cropping.
func (u *UI) cropBar() layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		hint := "在图片上拖动以选择裁剪区域"
		if u.crop.have {
			w := int(math.Round(u.crop.r.MaxX - u.crop.r.MinX))
			h := int(math.Round(u.crop.r.MaxY - u.crop.r.MinY))
			hint = fmt.Sprintf("裁剪区域 %d × %d", w, h)
		}
		return u.box(boxStyle{radius: 10, bg: u.pal.Panel, border: u.pal.Border2, padX: 12, padY: 8},
			func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					rigid(u.icon("square", 15, u.pal.Primary)),
					gapW(8),
					rigid(u.text(11.5, font.Medium, u.pal.Text, hint)),
					gapW(14),
					rigid(u.button("crop.ok", "确认裁剪", "check", btnPrimary, btnSmall, u.applyCrop)),
					gapW(6),
					rigid(u.button("crop.cancel", "取消", "close", btnSecondary, btnSmall,
						func() { u.crop = cropState{} })),
				)
			})(gtx)
	}
}
