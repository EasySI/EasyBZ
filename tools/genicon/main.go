// Command genicon renders the EasyBZ application icon: a gradient rounded
// square with the white word "Easy". It is a build-time helper, not part of
// the application.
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

	// Fit "Easy" to ~58% of the tile width.
	faceSize := n * 0.255
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: faceSize, DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		fatal(err)
	}
	defer face.Close()
	d := font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}),
		Face: face,
	}
	w := d.MeasureString("Easy")
	target := fixed.I(int(0.58 * n))
	if w > 0 {
		faceSize *= float64(target) / float64(w)
	}
	face2, err := opentype.NewFace(f, &opentype.FaceOptions{Size: faceSize, DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		fatal(err)
	}
	defer face2.Close()
	d.Face = face2
	w = d.MeasureString("Easy")
	m := face2.Metrics()
	x := (masterSize - w.Round()) / 2
	y := masterSize/2 + (m.Ascent-m.Descent).Round()/2
	d.Dot = fixed.P(x, y)
	d.DrawString("Easy")
	return img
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
