// Command genicon renders the EasyBZ application icon: a gradient rounded
// square with a white italic "e". It is a build-time helper, not part of the
// application.
//
// Usage (from the repository root):
//
//	go run ./tools/genicon
//
// It writes PNGs, an ICO (Windows) and an ICNS (macOS) to assets/icons/.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sort"

	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

const masterSize = 1024

// pngSizes are the standalone PNG sizes written to disk.
var pngSizes = []int{16, 24, 32, 48, 64, 128, 256, 512}

func main() {
	root, err := repoRoot()
	if err != nil {
		fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, "assets", "fonts", "bold.otf"))
	if err != nil {
		fatal(err)
	}
	f, err := opentype.Parse(data)
	if err != nil {
		fatal(err)
	}

	master := render(f)
	outDir := filepath.Join(root, "assets", "icons")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fatal(err)
	}

	imgs := make(map[int]*image.RGBA, len(pngSizes))
	for _, s := range pngSizes {
		img := scale(master, s)
		imgs[s] = img
		if err := writePNG(filepath.Join(outDir, fmt.Sprintf("easybz-%d.png", s)), img); err != nil {
			fatal(err)
		}
	}
	// easybz.png is the canonical name used by Linux desktop entries.
	if err := writePNG(filepath.Join(outDir, "easybz.png"), imgs[256]); err != nil {
		fatal(err)
	}
	if err := writeICO(filepath.Join(outDir, "easybz.ico"), imgs); err != nil {
		fatal(err)
	}
	if err := writeICNS(filepath.Join(outDir, "easybz.icns"), master, imgs); err != nil {
		fatal(err)
	}
	fmt.Println("icons written to", outDir)
}

// render draws the master icon at masterSize and returns it.
func render(f *sfnt.Font) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, masterSize, masterSize))
	n := float64(masterSize)
	half := n / 2
	radius := n * 0.22
	c1 := color.NRGBA{R: 0x4f, G: 0x46, B: 0xe5, A: 0xff} // indigo
	c2 := color.NRGBA{R: 0x06, G: 0xb6, B: 0xd4, A: 0xff} // cyan

	for y := 0; y < masterSize; y++ {
		for x := 0; x < masterSize; x++ {
			px := float64(x) + 0.5 - half
			py := float64(y) + 0.5 - half
			qx := math.Abs(px) - (half - radius)
			qy := math.Abs(py) - (half - radius)
			d := math.Hypot(math.Max(qx, 0), math.Max(qy, 0)) + math.Min(math.Max(qx, qy), 0) - radius
			cov := 0.5 - d
			if cov <= 0 {
				continue
			}
			if cov > 1 {
				cov = 1
			}
			t := (px+py)/(2*n) + 0.5
			col := lerp(c1, c2, t)
			col.A = uint8(float64(col.A) * cov)
			img.Set(x, y, col)
		}
	}

	// Fit a single lowercase "e" to ~52% of the tile width.
	const glyph = "e"
	faceSize := n * 0.7
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: faceSize, DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		fatal(err)
	}
	defer face.Close()
	measure := font.Drawer{Face: face}
	b, _ := measure.BoundString(glyph)
	if gw := float64(b.Max.X-b.Min.X) / 64; gw > 0 {
		faceSize *= (0.52 * n) / gw
	}
	face2, err := opentype.NewFace(f, &opentype.FaceOptions{Size: faceSize, DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		fatal(err)
	}
	defer face2.Close()

	// Render the glyph into an alpha mask so it can be sheared and shaded.
	mask := image.NewAlpha(image.Rect(0, 0, masterSize, masterSize))
	md := font.Drawer{Dst: mask, Src: image.NewUniform(color.Alpha{A: 0xff}), Face: face2}
	b, _ = md.BoundString(glyph)
	gw := float64(b.Max.X-b.Min.X) / 64
	gh := float64(b.Max.Y-b.Min.Y) / 64
	dotX := (n-gw)/2 - float64(b.Min.X)/64
	dotY := (n-gh)/2 - float64(b.Min.Y)/64
	md.Dot = fixed.P(int(math.Round(dotX)), int(math.Round(dotY)))
	md.DrawString(glyph)

	// Shear the glyph rightward for an italic look.
	const shear = 0.24
	cy := n / 2
	sheared := image.NewAlpha(mask.Bounds())
	for y := 0; y < masterSize; y++ {
		for x := 0; x < masterSize; x++ {
			sx := float64(x) + shear*(float64(y)-cy)
			if a := sampleAlpha(mask, sx, float64(y)); a > 0 {
				sheared.Pix[sheared.PixOffset(x, y)] = uint8(math.Round(a * 255))
			}
		}
	}

	// Layer a soft shadow, an extruded edge and a shaded glyph face to give
	// the icon depth.
	soft := boxBlur(sheared, 8)
	stamp(img, soft, 16, 20, 0.45, func(float64) color.NRGBA {
		return color.NRGBA{A: 0xff}
	})
	edge := color.NRGBA{R: 0x1e, G: 0x1b, B: 0x4b, A: 0xff}
	for i := 10; i >= 1; i-- {
		off := float64(i)
		stamp(img, sheared, off*0.8, off*1.1, 0.08, func(float64) color.NRGBA { return edge })
	}
	topY := dotY + float64(b.Min.Y)/64
	botY := topY + gh
	stamp(img, sheared, 0, 0, 1, func(y float64) color.NRGBA {
		t := (y - topY) / (botY - topY)
		return lerp(color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
			color.NRGBA{R: 0xcf, G: 0xe0, B: 0xff, A: 0xff}, t)
	})
	return img
}

// stamp composites mask m onto dst, shifted by (dx, dy). colorAt maps a
// destination row to the colour painted; opacity scales the coverage.
func stamp(dst *image.RGBA, m *image.Alpha, dx, dy, opacity float64, colorAt func(y float64) color.NRGBA) {
	for y := 0; y < dst.Bounds().Dy(); y++ {
		for x := 0; x < dst.Bounds().Dx(); x++ {
			a := sampleAlpha(m, float64(x)-dx, float64(y)-dy)
			if a <= 0 {
				continue
			}
			over(dst, x, y, colorAt(float64(y)), a*opacity)
		}
	}
}

// boxBlur returns a separable box-blurred copy of src.
func boxBlur(src *image.Alpha, radius int) *image.Alpha {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	tmp := image.NewAlpha(b)
	dst := image.NewAlpha(b)
	div := 2*radius + 1
	clampX := func(x int) int {
		if x < 0 {
			return 0
		}
		if x >= w {
			return w - 1
		}
		return x
	}
	clampY := func(y int) int {
		if y < 0 {
			return 0
		}
		if y >= h {
			return h - 1
		}
		return y
	}
	for y := 0; y < h; y++ {
		sum := 0
		for x := -radius; x <= radius; x++ {
			sum += int(src.Pix[src.PixOffset(clampX(x), y)])
		}
		for x := 0; x < w; x++ {
			tmp.Pix[tmp.PixOffset(x, y)] = uint8(sum / div)
			sum -= int(src.Pix[src.PixOffset(clampX(x-radius), y)])
			sum += int(src.Pix[src.PixOffset(clampX(x+radius+1), y)])
		}
	}
	for x := 0; x < w; x++ {
		sum := 0
		for y := -radius; y <= radius; y++ {
			sum += int(tmp.Pix[tmp.PixOffset(x, clampY(y))])
		}
		for y := 0; y < h; y++ {
			dst.Pix[dst.PixOffset(x, y)] = uint8(sum / div)
			sum -= int(tmp.Pix[tmp.PixOffset(x, clampY(y-radius))])
			sum += int(tmp.Pix[tmp.PixOffset(x, clampY(y+radius+1))])
		}
	}
	return dst
}

// sampleAlpha bilinearly samples the glyph mask at (x, y), returning coverage
// in [0,1]. Out-of-bounds samples are fully transparent.
func sampleAlpha(m *image.Alpha, x, y float64) float64 {
	x -= 0.5
	y -= 0.5
	x0 := int(math.Floor(x))
	y0 := int(math.Floor(y))
	fx := x - float64(x0)
	fy := y - float64(y0)
	at := func(px, py int) float64 {
		if px < 0 || py < 0 || px >= m.Bounds().Dx() || py >= m.Bounds().Dy() {
			return 0
		}
		return float64(m.Pix[m.PixOffset(px, py)]) / 255
	}
	top := at(x0, y0)*(1-fx) + at(x0+1, y0)*fx
	bot := at(x0, y0+1)*(1-fx) + at(x0+1, y0+1)*fx
	return top*(1-fy) + bot*fy
}

// over blends c with coverage a onto dst using source-over compositing. dst
// holds premultiplied RGBA values, as image.RGBA requires.
func over(dst *image.RGBA, x, y int, c color.NRGBA, a float64) {
	if a > 1 {
		a = 1
	}
	sa := a * float64(c.A) / 255
	if sa <= 0 {
		return
	}
	o := dst.PixOffset(x, y)
	channels := [3]uint8{c.R, c.G, c.B}
	for i := 0; i < 3; i++ {
		dst.Pix[o+i] = uint8(float64(dst.Pix[o+i])*(1-sa) + float64(channels[i])*sa)
	}
	dst.Pix[o+3] = uint8(float64(dst.Pix[o+3])*(1-sa) + 255*sa)
}

func lerp(a, b color.NRGBA, t float64) color.NRGBA {
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	mix := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t + 0.5) }
	return color.NRGBA{R: mix(a.R, b.R), G: mix(a.G, b.G), B: mix(a.B, b.B), A: 0xff}
}

func scale(src *image.RGBA, size int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, size, size))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)
	return dst
}

func writePNG(path string, img *image.RGBA) error {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

// writeICO writes a multi-size ICO using PNG-compressed entries (Vista+).
func writeICO(path string, imgs map[int]*image.RGBA) error {
	var entries []int
	for s := range imgs {
		if s <= 256 {
			entries = append(entries, s)
		}
	}
	sort.Ints(entries)

	datas := make([][]byte, len(entries))
	for i, s := range entries {
		var buf bytes.Buffer
		if err := png.Encode(&buf, imgs[s]); err != nil {
			return err
		}
		datas[i] = buf.Bytes()
	}

	var out bytes.Buffer
	binary.Write(&out, binary.LittleEndian, uint16(0)) // reserved
	binary.Write(&out, binary.LittleEndian, uint16(1)) // type: icon
	binary.Write(&out, binary.LittleEndian, uint16(len(entries)))

	offset := 6 + 16*len(entries)
	for i, s := range entries {
		b := byte(s)
		if s >= 256 {
			b = 0
		}
		out.Write([]byte{b, b, 0, 0}) // width, height, colors, reserved
		binary.Write(&out, binary.LittleEndian, uint16(1))
		binary.Write(&out, binary.LittleEndian, uint16(32))
		binary.Write(&out, binary.LittleEndian, uint32(len(datas[i])))
		binary.Write(&out, binary.LittleEndian, uint32(offset))
		offset += len(datas[i])
	}
	for _, d := range datas {
		out.Write(d)
	}
	return os.WriteFile(path, out.Bytes(), 0o644)
}

// writeICNS writes a modern PNG-based Apple icon.
func writeICNS(path string, master *image.RGBA, imgs map[int]*image.RGBA) error {
	// Element type -> pixel size.
	elements := []struct {
		typ  string
		size int
	}{
		{"icp4", 16},
		{"icp5", 32},
		{"icp6", 64},
		{"ic07", 128},
		{"ic08", 256},
		{"ic09", 512},
		{"ic10", 1024},
	}

	var body bytes.Buffer
	for _, e := range elements {
		img := imgs[e.size]
		if e.size == 1024 {
			img = master
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			return err
		}
		body.WriteString(e.typ)
		binary.Write(&body, binary.BigEndian, uint32(8+buf.Len()))
		body.Write(buf.Bytes())
	}

	var out bytes.Buffer
	out.WriteString("icns")
	binary.Write(&out, binary.BigEndian, uint32(8+body.Len()))
	out.Write(body.Bytes())
	return os.WriteFile(path, out.Bytes(), 0o644)
}

// repoRoot locates the repository root from this source file.
func repoRoot() (string, error) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "", fmt.Errorf("cannot locate source file")
	}
	return filepath.Dir(filepath.Dir(filepath.Dir(file))), nil
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "genicon:", err)
	os.Exit(1)
}
