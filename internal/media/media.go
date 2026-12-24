// Package media centralises image decoding and thumbnail generation so every
// layer (import, canvas, thumbnails) understands the same set of formats.
package media

import (
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"strings"

	// Register decoders. JPEG/PNG/GIF come from the standard library; the
	// remainders are supplied by golang.org/x/image.
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	"golang.org/x/image/draw"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

// Extensions lists the file extensions (lower-case, with dot) we can decode.
var Extensions = []string{".jpg", ".jpeg", ".png", ".gif", ".bmp", ".tif", ".tiff", ".webp"}

// IsSupported reports whether name has a decodable image extension.
func IsSupported(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	for _, e := range Extensions {
		if ext == e {
			return true
		}
	}
	return false
}

// Config decodes only the image header, returning its pixel dimensions.
func Config(path string) (w, h int, err error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return 0, 0, err
	}
	return cfg.Width, cfg.Height, nil
}

// maxPixels bounds the raster size a single decode may allocate. It guards
// against decompression bombs — small files whose header declares an enormous
// image (e.g. a 50000x50000 PNG) that would otherwise exhaust memory.
const maxPixels = int64(100_000_000) // 100 megapixels

// Decode reads and decodes a full image from path. The header is inspected
// first and oversized images are rejected before any pixel buffer is allocated.
func Decode(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return nil, err
	}
	if int64(cfg.Width)*int64(cfg.Height) > maxPixels {
		return nil, fmt.Errorf("图片尺寸过大：%d×%d", cfg.Width, cfg.Height)
	}
	// DecodeConfig consumed the header; rewind so the full decode starts over.
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	img, _, err := image.Decode(f)
	return img, err
}

// DecodeReader decodes an image from an arbitrary reader.
func DecodeReader(r io.Reader) (image.Image, error) {
	img, _, err := image.Decode(r)
	return img, err
}

var ErrUnsupported = errors.New("unsupported image format")

// Thumbnail scales img down so its largest side is at most max, keeping the
// aspect ratio. Images already smaller than max are returned unchanged.
func Thumbnail(img image.Image, max int) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 || max <= 0 {
		return img
	}
	if w <= max && h <= max {
		return img
	}
	scale := float64(max) / float64(w)
	if h > w {
		scale = float64(max) / float64(h)
	}
	nw := int(float64(w)*scale + 0.5)
	nh := int(float64(h)*scale + 0.5)
	if nw < 1 {
		nw = 1
	}
	if nh < 1 {
		nh = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	// ApproxBiLinear is a good speed/quality trade-off for thumbnails. Its
	// RGBA/NRGBA fast paths also avoid the per-pixel img.At()/Set() interface
	// dispatch the previous nearest-neighbour loop paid for every sample.
	draw.ApproxBiLinear.Scale(dst, dst.Bounds(), img, b, draw.Src, nil)
	return dst
}
