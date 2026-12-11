package ui

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"gioui.org/widget/material"
)

func writePng(t *testing.T, path string, w, h int) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x), G: uint8(y), B: 90, A: 255})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

// waitDecoded drains background results until the image at path is cached (or
// the deadline expires). Image construction happens on the UI goroutine via
// drainDecodes, mirroring what Layout does each frame.
func waitDecoded(t *testing.T, u *UI, path string, thumb bool, wantW int) sceneImage {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		u.drainDecodes()
		var (
			s  sceneImage
			ok bool
		)
		if thumb {
			s, ok = u.thumbOp(path)
		} else {
			s, ok = u.imageOp(path)
		}
		if ok {
			if s.size.X != wantW {
				t.Fatalf("decoded width = %d, want %d", s.size.X, wantW)
			}
			return s
		}
		if time.Now().After(deadline) {
			t.Fatalf("decode timed out for %s", path)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func TestAsyncImageDecode(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "p.png")
	writePng(t, path, 20, 10)

	u := New(material.NewTheme())
	var invalidated atomic.Int32
	u.SetInvalidate(func() { invalidated.Add(1) })

	// First request must not block on decoding; it returns a placeholder.
	if _, ok := u.imageOp(path); ok {
		t.Fatal("first imageOp should return a placeholder")
	}
	waitDecoded(t, u, path, false, 20)

	// A second lookup is served from cache without re-scheduling.
	if _, ok := u.imageOp(path); !ok {
		t.Fatal("cached image should be available")
	}
	if invalidated.Load() == 0 {
		t.Error("decoder should have requested a redraw")
	}
}

func TestAsyncThumbDecode(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "p.png")
	writePng(t, path, 200, 100)

	u := New(material.NewTheme())
	u.cfg.ThumbnailSize = 64
	if _, ok := u.thumbOp(path); ok {
		t.Fatal("first thumbOp should return a placeholder")
	}
	s := waitDecoded(t, u, path, true, 64)
	if s.size.Y != 32 {
		t.Errorf("thumbnail height = %d, want 32", s.size.Y)
	}
}
