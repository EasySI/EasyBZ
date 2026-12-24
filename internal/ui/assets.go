package ui

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/png"
	"log"

	"gioui.org/font"
	"gioui.org/font/opentype"
	"gioui.org/op/paint"
	"gioui.org/text"

	"github.com/EasySI/EasyBZ/assets"
)

// fontFamily is the typeface name registered for the bundled CJK fonts.
const fontFamily = font.Typeface("EasyBZ")

// loadShaper builds a text shaper backed by the embedded Noto Sans SC subset.
func loadShaper() (*text.Shaper, error) {
	specs := []struct {
		file   string
		weight font.Weight
	}{
		{"regular.otf", font.Normal},
		{"medium.otf", font.Medium},
		{"bold.otf", font.Bold},
	}
	faces := make([]text.FontFace, 0, len(specs))
	for _, s := range specs {
		data, err := assets.FS.ReadFile("fonts/" + s.file)
		if err != nil {
			return nil, err
		}
		face, err := opentype.Parse(data)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", s.file, err)
		}
		faces = append(faces, text.FontFace{
			Face: face,
			Font: font.Font{Typeface: fontFamily, Weight: s.weight},
		})
	}
	return text.NewShaper(text.WithCollection(faces)), nil
}

// iconNames lists the icon atlas cells in row-major order. It must match the
// order used when the atlas was generated from docs/design/src/icons.js.
var iconNames = []string{
	"cursor", "square", "polygon", "point", "polyline", "rotate", "undo", "redo",
	"zoomIn", "zoomOut", "fit", "folder", "image", "settings", "sun", "moon",
	"search", "plus", "trash", "eye", "lock", "chevronDown", "close", "minimize",
	"maximize", "check", "alert", "list", "tag", "layers", "save", "upload",
	"download", "keyboard", "info", "play", "stop", "sparkles", "brush", "eraser",
	"grid", "move", "more", "arrowLeft", "arrowRight", "external", "database", "cpu",
	"sliders", "globe", "palette", "clock", "fileText", "chart", "crosshair", "panelLeft",
	"history", "filter", "scan", "wand", "maximize2",
}

const iconCell = 64

type iconKey struct {
	index int
	col   colorNRGBA
}

// colorNRGBA is a comparable alias of color.NRGBA.
type colorNRGBA struct {
	R, G, B, A uint8
}

type iconSet struct {
	cols  int
	rows  int
	atlas *image.RGBA
	index map[string]int
	cache map[iconKey]paint.ImageOp
}

func loadIconSet() *iconSet {
	data, err := assets.FS.ReadFile("ui/icons.png")
	if err != nil {
		log.Printf("easybz: load icon atlas: %v", err)
		return &iconSet{index: map[string]int{}, cache: map[iconKey]paint.ImageOp{}}
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		log.Printf("easybz: decode icon atlas: %v", err)
		return &iconSet{index: map[string]int{}, cache: map[iconKey]paint.ImageOp{}}
	}
	b := img.Bounds()
	rgba := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(rgba, rgba.Bounds(), img, b.Min, draw.Src)

	s := &iconSet{
		cols:  b.Dx() / iconCell,
		rows:  b.Dy() / iconCell,
		atlas: rgba,
		index: make(map[string]int, len(iconNames)),
		cache: make(map[iconKey]paint.ImageOp),
	}
	for i, name := range iconNames {
		s.index[name] = i
	}
	return s
}

// op returns a cached paint operation for the tinted icon. The returned image
// is a fresh 64x64 premultiplied RGBA cell.
func (s *iconSet) op(name string, col color.NRGBA) (paint.ImageOp, bool) {
	idx, ok := s.index[name]
	if !ok {
		return paint.ImageOp{}, false
	}
	key := iconKey{index: idx, col: colorNRGBA{col.R, col.G, col.B, col.A}}
	if op, ok := s.cache[key]; ok {
		return op, true
	}
	r := idx % s.cols
	c := idx / s.cols

	dst := image.NewRGBA(image.Rect(0, 0, iconCell, iconCell))
	for y := 0; y < iconCell; y++ {
		for x := 0; x < iconCell; x++ {
			// Read from the atlas using absolute cell coordinates; PixOffset
			// already accounts for the atlas origin.
			so := s.atlas.PixOffset(r*iconCell+x, c*iconCell+y)
			// The atlas stores white strokes with coverage in the alpha channel.
			a := uint32(s.atlas.Pix[so+3])
			if a == 0 {
				continue
			}
			a = a * uint32(col.A) / 255
			do := dst.PixOffset(x, y)
			dst.Pix[do+0] = uint8(uint32(col.R) * a / 255)
			dst.Pix[do+1] = uint8(uint32(col.G) * a / 255)
			dst.Pix[do+2] = uint8(uint32(col.B) * a / 255)
			dst.Pix[do+3] = uint8(a)
		}
	}
	op := paint.NewImageOp(dst)
	s.cache[key] = op
	return op, true
}

type sceneImage struct {
	op   paint.ImageOp
	size image.Point
}

type sceneSet map[string]sceneImage

// loadAppMark loads the generated application icon used for the in-app brand
// mark. It reports false when the image cannot be decoded so callers can fall
// back to a drawn mark.
func loadAppMark() (sceneImage, bool) {
	data, err := assets.FS.ReadFile("icons/easybz-256.png")
	if err != nil {
		log.Printf("easybz: load app icon: %v", err)
		return sceneImage{}, false
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		log.Printf("easybz: decode app icon: %v", err)
		return sceneImage{}, false
	}
	return sceneImage{op: paint.NewImageOp(img), size: img.Bounds().Size()}, true
}

func loadScenes() sceneSet {
	files := map[string]string{
		"street":      "scenes/street.png",
		"aerial":      "scenes/aerial.png",
		"thumb1":      "scenes/thumb1.png",
		"thumb2":      "scenes/thumb2.png",
		"thumb3":      "scenes/thumb3.png",
		"thumb4":      "scenes/thumb4.png",
		"welcome_art": "scenes/welcome_art.png",
	}
	out := make(sceneSet, len(files))
	for name, file := range files {
		data, err := assets.FS.ReadFile(file)
		if err != nil {
			log.Printf("easybz: load scene %s: %v", name, err)
			continue
		}
		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			log.Printf("easybz: decode scene %s: %v", name, err)
			continue
		}
		out[name] = sceneImage{op: paint.NewImageOp(img), size: img.Bounds().Size()}
	}
	return out
}
