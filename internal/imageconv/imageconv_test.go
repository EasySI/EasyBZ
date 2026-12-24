package imageconv

import (
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestFormatByExt(t *testing.T) {
	cases := map[string]string{
		".jpeg": "jpg",
		".JPE":  "jpg",
		"tif":   "tiff",
		".PNG":  "png",
		".webp": "webp",
	}
	for in, want := range cases {
		f, ok := FormatByExt(in)
		if !ok || f.Ext != want {
			t.Errorf("FormatByExt(%q) = %q, %v; want %q", in, f.Ext, ok, want)
		}
	}
	if _, ok := FormatByExt(".txt"); ok {
		t.Errorf("FormatByExt(.txt) should not resolve")
	}
}

func TestNeedsQualityAndCanEncode(t *testing.T) {
	if !NeedsQuality("jpg") || !NeedsQuality("webp") {
		t.Error("jpeg/webp should use a quality setting")
	}
	if NeedsQuality("png") {
		t.Error("png should not use a quality setting")
	}
	for _, ext := range []string{"png", "jpg", "gif", "bmp", "tiff"} {
		if !CanEncode(ext) {
			t.Errorf("CanEncode(%q) = false", ext)
		}
	}
	if CanEncode("webp") {
		t.Error("webp requires ffmpeg and should not report native support")
	}
}

func writeSource(t *testing.T, path string) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 8, 6))
	for y := 0; y < 6; y++ {
		for x := 0; x < 8; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x * 30), G: uint8(y * 40), B: 120, A: 255})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func TestConvertNativeFormats(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.png")
	writeSource(t, src)

	for _, ext := range []string{"jpg", "gif", "bmp", "tiff", "png"} {
		out := filepath.Join(dir, "out."+ext)
		res, err := Convert(Options{Input: src, Output: out, Format: ext, Quality: 85})
		if err != nil {
			t.Fatalf("convert to %s: %v", ext, err)
		}
		if res.Path != out {
			t.Errorf("result path = %q, want %q", res.Path, out)
		}
		st, err := os.Stat(out)
		if err != nil || st.Size() == 0 {
			t.Errorf("%s output missing or empty: %v", ext, err)
		}
	}
}

func TestConvertJPEGToPNG(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.jpg")
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for i := range img.Pix {
		img.Pix[i] = 0xff
	}
	f, err := os.Create(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(f, img, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()

	out := filepath.Join(dir, "dst.png")
	if _, err := Convert(Options{Input: src, Output: out, Format: "png"}); err != nil {
		t.Fatalf("jpeg->png: %v", err)
	}
	if _, err := os.Stat(out); err != nil {
		t.Fatalf("output missing: %v", err)
	}
}

func TestConvertWebPNeedsFFmpeg(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.png")
	writeSource(t, src)
	_, err := Convert(Options{Input: src, Output: filepath.Join(dir, "out.webp"), Format: "webp"})
	if err != ErrNoFFmpeg {
		t.Fatalf("err = %v, want ErrNoFFmpeg", err)
	}
}

func TestConvertWebPWithFFmpeg(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg not installed")
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "src.png")
	writeSource(t, src)
	out := filepath.Join(dir, "out.webp")
	res, err := Convert(Options{Input: src, Output: out, Format: "webp", Quality: 80, FFmpeg: ffmpeg})
	if err != nil {
		t.Fatalf("convert webp: %v", err)
	}
	if st, err := os.Stat(res.Path); err != nil || st.Size() == 0 {
		t.Fatalf("webp output missing or empty: %v", err)
	}
}
