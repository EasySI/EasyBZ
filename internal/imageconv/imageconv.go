// Package imageconv converts a single image file into another image format.
// Decoding reuses internal/media so every format the annotator understands can
// be used as input. PNG/JPEG/GIF/BMP/TIFF are encoded in pure Go; WebP needs
// the system ffmpeg because the Go ecosystem has no encoder for it.
package imageconv

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/image/bmp"
	"golang.org/x/image/tiff"

	"github.com/EasySI/EasyBZ/internal/media"
)

// Format is one selectable output format.
type Format struct {
	Ext  string // canonical extension without the dot
	Name string // display name
}

// Formats lists every output format offered by the converter, in display order.
var Formats = []Format{
	{Ext: "png", Name: "PNG"},
	{Ext: "jpg", Name: "JPEG"},
	{Ext: "gif", Name: "GIF"},
	{Ext: "bmp", Name: "BMP"},
	{Ext: "tiff", Name: "TIFF"},
	{Ext: "webp", Name: "WebP"},
}

// FormatByExt resolves an extension (with or without a dot, any case) to its
// canonical format. Common aliases like .jpeg/.jpe and .tif are accepted.
func FormatByExt(ext string) (Format, bool) {
	e := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(ext), "."))
	switch e {
	case "jpeg", "jpe":
		e = "jpg"
	case "tif":
		e = "tiff"
	}
	for _, f := range Formats {
		if f.Ext == e {
			return f, true
		}
	}
	return Format{}, false
}

// FormatName returns the display name for path's extension, or the upper-case
// extension when it is not one of the known formats.
func FormatName(path string) string {
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(path)), ".")
	if f, ok := FormatByExt(ext); ok {
		return f.Name
	}
	if ext == "" {
		return "—"
	}
	return strings.ToUpper(ext)
}

// NeedsQuality reports whether the format uses the lossy quality setting.
func NeedsQuality(ext string) bool {
	f, ok := FormatByExt(ext)
	return ok && (f.Ext == "jpg" || f.Ext == "webp")
}

// CanEncode reports whether ext can be written without external tools.
func CanEncode(ext string) bool {
	f, ok := FormatByExt(ext)
	if !ok {
		return false
	}
	switch f.Ext {
	case "png", "jpg", "gif", "bmp", "tiff":
		return true
	}
	return false
}

// Options configures a single conversion. Output must already contain the
// desired final file name and extension.
type Options struct {
	Input   string
	Output  string
	Format  string // canonical or aliased extension, e.g. "png" or "jpeg"
	Quality int    // 1..100 for JPEG/WebP; ignored otherwise
	FFmpeg  string // required for WebP output; empty disables it
}

// Result reports what was written.
type Result struct {
	Path  string
	Bytes int64
}

// ErrNoFFmpeg is returned when WebP output is requested without a usable
// ffmpeg binary.
var ErrNoFFmpeg = errors.New("输出 WebP 需要安装 ffmpeg")

// Convert decodes Input and writes it to Output in the requested format.
func Convert(o Options) (Result, error) {
	if strings.TrimSpace(o.Input) == "" {
		return Result{}, errors.New("未选择源图片")
	}
	if strings.TrimSpace(o.Output) == "" {
		return Result{}, errors.New("未指定输出路径")
	}
	f, ok := FormatByExt(o.Format)
	if !ok {
		return Result{}, fmt.Errorf("不支持的输出格式：%s", o.Format)
	}
	if f.Ext == "webp" {
		return convertWebP(o)
	}

	img, err := media.Decode(o.Input)
	if err != nil {
		return Result{}, fmt.Errorf("读取图片失败：%w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(o.Output), ".easybz-conv-*")
	if err != nil {
		return Result{}, fmt.Errorf("创建输出文件失败：%w", err)
	}
	tmpName := tmp.Name()
	encErr := encode(tmp, img, f.Ext, o.Quality)
	if cerr := tmp.Close(); encErr == nil {
		encErr = cerr
	}
	if encErr != nil {
		_ = os.Remove(tmpName)
		return Result{}, fmt.Errorf("编码图片失败：%w", encErr)
	}
	if err := os.Rename(tmpName, o.Output); err != nil {
		_ = os.Remove(tmpName)
		return Result{}, fmt.Errorf("保存图片失败：%w", err)
	}
	return statResult(o.Output)
}

func encode(w *os.File, img image.Image, ext string, quality int) error {
	switch ext {
	case "png":
		return png.Encode(w, img)
	case "jpg":
		return jpeg.Encode(w, flatten(img), &jpeg.Options{Quality: clampQuality(quality)})
	case "gif":
		return gif.Encode(w, img, nil)
	case "bmp":
		return bmp.Encode(w, flatten(img))
	case "tiff":
		return tiff.Encode(w, img, &tiff.Options{Compression: tiff.Deflate})
	}
	return fmt.Errorf("不支持的输出格式：%s", ext)
}

// convertWebP shells out to ffmpeg, which is the only practical way to encode
// WebP from Go without cgo.
func convertWebP(o Options) (Result, error) {
	if strings.TrimSpace(o.FFmpeg) == "" {
		return Result{}, ErrNoFFmpeg
	}
	tmp, err := os.CreateTemp(filepath.Dir(o.Output), ".easybz-conv-*.webp")
	if err != nil {
		return Result{}, fmt.Errorf("创建输出文件失败：%w", err)
	}
	tmpName := tmp.Name()
	_ = tmp.Close()
	args := []string{
		"-hide_banner", "-nostdin", "-loglevel", "error", "-y",
		"-i", o.Input,
		"-frames:v", "1",
		"-c:v", "libwebp", "-quality", strconv.Itoa(clampQuality(o.Quality)),
		"-f", "webp", tmpName,
	}
	cmd := exec.Command(o.FFmpeg, args...)
	noWindow(cmd)
	out, err := cmd.CombinedOutput()
	if err != nil {
		_ = os.Remove(tmpName)
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		return Result{}, fmt.Errorf("ffmpeg 编码 WebP 失败：%s", msg)
	}
	if err := os.Rename(tmpName, o.Output); err != nil {
		_ = os.Remove(tmpName)
		return Result{}, fmt.Errorf("保存图片失败：%w", err)
	}
	return statResult(o.Output)
}

func statResult(path string) (Result, error) {
	st, err := os.Stat(path)
	if err != nil {
		return Result{Path: path}, nil
	}
	return Result{Path: path, Bytes: st.Size()}, nil
}

// flatten composites img over white so lossy formats without an alpha channel
// render translucent pixels predictably instead of turning them black.
func flatten(img image.Image) image.Image {
	if o, ok := img.(interface{ Opaque() bool }); ok && o.Opaque() {
		return img
	}
	b := img.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(dst, dst.Bounds(), img, b.Min, draw.Over)
	return dst
}

func clampQuality(q int) int {
	if q < 1 {
		return 90
	}
	if q > 100 {
		return 100
	}
	return q
}
