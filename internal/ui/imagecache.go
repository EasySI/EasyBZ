package ui

import (
	"image"
	"image/color"
	"strconv"
	"strings"

	"gioui.org/op/paint"

	"github.com/EasySI/EasyBZ/internal/media"
)

// decodeResult is delivered by a background decoder to the UI goroutine.
type decodeResult struct {
	key   string
	thumb bool
	img   image.Image
	ok    bool
}

// decodeKey distinguishes full-image requests from thumbnail requests for the
// same path.
func decodeKey(path string, thumb bool) string {
	if thumb {
		return "t:" + path
	}
	return "i:" + path
}

// imageOp returns the cached full-resolution image at path. On a cache miss it
// schedules a background decode and returns false so the caller can draw a
// placeholder; a later frame swaps in the real image.
func (u *UI) imageOp(path string) (sceneImage, bool) {
	if path == "" {
		return sceneImage{}, false
	}
	if s, ok := u.imgs[path]; ok {
		return s, s.size.X > 0
	}
	u.scheduleDecode(path, false)
	return sceneImage{}, false
}

// thumbOp returns the cached downscaled thumbnail for path, scheduling a
// background decode on a miss.
func (u *UI) thumbOp(path string) (sceneImage, bool) {
	if path == "" {
		return sceneImage{}, false
	}
	if s, ok := u.thumbs[path]; ok {
		return s, s.size.X > 0
	}
	u.scheduleDecode(path, true)
	return sceneImage{}, false
}

// scheduleDecode starts a background decode for path unless one is already in
// flight. It must run on the UI goroutine; the worker only sends its result on
// the results channel, so imgs/thumbs/pending stay UI-goroutine-owned.
func (u *UI) scheduleDecode(path string, thumb bool) {
	if u.results == nil {
		u.results = make(chan decodeResult, 128)
	}
	if u.pending == nil {
		u.pending = make(map[string]bool)
	}
	k := decodeKey(path, thumb)
	if u.pending[k] {
		return
	}
	u.pending[k] = true
	max := u.cfg.ThumbnailSize
	if max <= 0 {
		max = 320
	}
	go func() {
		res := decodeResult{key: path, thumb: thumb}
		if img, err := media.Decode(path); err == nil {
			if thumb {
				img = media.Thumbnail(img, max)
			}
			res.img, res.ok = img, true
		}
		u.results <- res
		if u.onDecoded != nil {
			u.onDecoded() // schedule a frame so the result is drained promptly
		}
	}()
}

// drainDecodes moves any completed background decodes into the caches. It runs
// on the UI goroutine at the start of each frame.
func (u *UI) drainDecodes() {
	if u.results == nil {
		return
	}
	if u.imgs == nil {
		u.imgs = make(map[string]sceneImage)
	}
	if u.thumbs == nil {
		u.thumbs = make(map[string]sceneImage)
	}
	for {
		select {
		case r := <-u.results:
			delete(u.pending, decodeKey(r.key, r.thumb))
			var s sceneImage
			if r.ok {
				s = sceneImage{op: paint.NewImageOp(r.img), size: r.img.Bounds().Size()}
			}
			if r.thumb {
				u.thumbs[r.key] = s
			} else {
				u.imgs[r.key] = s
			}
		default:
			return
		}
	}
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
