package ui

import (
	"image/color"
	"strconv"
	"strings"

	"gioui.org/op/paint"

	"github.com/EasySI/EasyBZ/internal/media"
)

// imageOp loads and caches the full-resolution image at path. A missing or
// undecodable file is cached as an empty entry so we do not retry every frame.
func (u *UI) imageOp(path string) (sceneImage, bool) {
	if path == "" {
		return sceneImage{}, false
	}
	if s, ok := u.imgs[path]; ok {
		return s, s.size.X > 0
	}
	img, err := media.Decode(path)
	if err != nil {
		u.imgs[path] = sceneImage{}
		return sceneImage{}, false
	}
	s := sceneImage{op: paint.NewImageOp(img), size: img.Bounds().Size()}
	u.imgs[path] = s
	return s, true
}

// thumbOp loads and caches a downscaled thumbnail for path.
func (u *UI) thumbOp(path string) (sceneImage, bool) {
	if path == "" {
		return sceneImage{}, false
	}
	if s, ok := u.thumbs[path]; ok {
		return s, s.size.X > 0
	}
	img, err := media.Decode(path)
	if err != nil {
		u.thumbs[path] = sceneImage{}
		return sceneImage{}, false
	}
	max := u.cfg.ThumbnailSize
	if max <= 0 {
		max = 320
	}
	thumb := media.Thumbnail(img, max)
	s := sceneImage{op: paint.NewImageOp(thumb), size: thumb.Bounds().Size()}
	u.thumbs[path] = s
	return s, true
}

// parseColor turns "#rrggbb" (or "rrggbb") into a colour, falling back to def.
func parseColor(s string, def color.NRGBA) color.NRGBA {
	s = strings.TrimSpace(strings.TrimPrefix(s, "#"))
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) != 6 {
		return def
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return def
	}
	return color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 0xff}
}

// labelPalette is the default colour cycle for labels without an explicit one.
var labelPalette = []color.NRGBA{
	c(0xf97316), c(0x3b82f6), c(0x10b981), c(0xef4444),
	c(0x8b5cf6), c(0xec4899), c(0x06b6d4), c(0xf59e0b),
}

func paletteColor(i int) color.NRGBA {
	if len(labelPalette) == 0 {
		return c(0x3b82f6)
	}
	return labelPalette[((i%len(labelPalette))+len(labelPalette))%len(labelPalette)]
}
