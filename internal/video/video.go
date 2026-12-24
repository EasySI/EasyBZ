// Package video wraps the system ffmpeg/ffprobe binaries so EasyBZ can probe
// videos, extract frames at a fixed interval and stream preview frames for the
// in-app player. Pure Go has no full H.264 decoder, so the tools are a runtime
// dependency; callers should surface Detect's error with install guidance.
package video

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Extensions lists the video container extensions offered by the file picker.
// ffmpeg can demux far more than this, which is why the picker also offers a
// "show all files" toggle; the list simply keeps the common cases convenient.
var Extensions = []string{
	".mp4", ".m4v", ".mov", ".mkv", ".avi", ".webm", ".flv", ".wmv",
	".ts", ".mts", ".m2ts", ".mpg", ".mpeg", ".3gp", ".3g2", ".ogv",
	".vob", ".asf", ".rm", ".rmvb", ".divx", ".f4v",
}

// IsVideo reports whether name has a known video extension.
func IsVideo(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	for _, e := range Extensions {
		if ext == e {
			return true
		}
	}
	return false
}

// Tools holds the resolved paths to the ffmpeg and ffprobe executables.
type Tools struct {
	FFmpeg  string
	FFprobe string
}

var (
	toolsMu    sync.Mutex
	toolsCache Tools
	toolsErr   error
	toolsDone  bool
)

// Detect locates ffmpeg and ffprobe on PATH (or in $EASYBZ_FFMPEG). Results are
// cached; call ResetDetection to re-check after the user installs them.
func Detect() (Tools, error) {
	toolsMu.Lock()
	defer toolsMu.Unlock()
	if toolsDone {
		return toolsCache, toolsErr
	}
	toolsDone = true
	ff, err := findTool("ffmpeg")
	if err != nil {
		toolsErr = fmt.Errorf("未找到 ffmpeg")
		return toolsCache, toolsErr
	}
	fp, err := findTool("ffprobe")
	if err != nil {
		toolsErr = fmt.Errorf("未找到 ffprobe")
		return toolsCache, toolsErr
	}
	toolsCache = Tools{FFmpeg: ff, FFprobe: fp}
	toolsErr = nil
	return toolsCache, nil
}

// ResetDetection clears the cached lookup so the next Detect re-runs LookPath.
func ResetDetection() {
	toolsMu.Lock()
	toolsDone = false
	toolsErr = nil
	toolsCache = Tools{}
	toolsMu.Unlock()
}

func findTool(name string) (string, error) {
	if dir := strings.TrimSpace(os.Getenv("EASYBZ_FFMPEG")); dir != "" {
		for _, cand := range []string{name, name + ".exe"} {
			p := filepath.Join(dir, cand)
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				return p, nil
			}
		}
	}
	return exec.LookPath(name)
}

// Info describes the first video stream of a file.
type Info struct {
	Path     string
	Width    int
	Height   int
	FPS      float64
	Duration time.Duration
	Frames   int
	Size     int64
}

type probeDoc struct {
	Streams []struct {
		Width        int    `json:"width"`
		Height       int    `json:"height"`
		AvgFrameRate string `json:"avg_frame_rate"`
		RFrameRate   string `json:"r_frame_rate"`
		NbFrames     string `json:"nb_frames"`
		Duration     string `json:"duration"`
	} `json:"streams"`
	Format struct {
		Duration string `json:"duration"`
	} `json:"format"`
}

// probeTimeout bounds ffprobe so a corrupt, remote or otherwise unreadable file
// cannot leave the caller waiting indefinitely.
const probeTimeout = 20 * time.Second

// Probe reads stream metadata for path using ffprobe.
func Probe(path string) (Info, error) {
	tools, err := Detect()
	if err != nil {
		return Info{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), probeTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, tools.FFprobe,
		"-v", "error",
		"-select_streams", "v:0",
		"-show_entries", "stream=width,height,avg_frame_rate,r_frame_rate,nb_frames,duration:format=duration",
		"-of", "json",
		path,
	)
	noWindow(cmd)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return Info{}, errors.New("读取视频信息超时")
		}
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return Info{}, fmt.Errorf("无法读取视频信息：%s", msg)
	}
	return parseProbe(path, out)
}

func parseProbe(path string, data []byte) (Info, error) {
	var doc probeDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		return Info{}, fmt.Errorf("解析视频信息失败：%w", err)
	}
	info := Info{Path: path}
	if len(doc.Streams) > 0 {
		s := doc.Streams[0]
		info.Width = s.Width
		info.Height = s.Height
		info.FPS = parseRate(s.AvgFrameRate)
		if info.FPS <= 0 {
			info.FPS = parseRate(s.RFrameRate)
		}
		if d := parseSeconds(s.Duration); d > 0 {
			info.Duration = d
		}
		if n, err := strconv.Atoi(strings.TrimSpace(s.NbFrames)); err == nil && n > 0 {
			info.Frames = n
		}
	}
	if info.Duration <= 0 {
		info.Duration = parseSeconds(doc.Format.Duration)
	}
	if info.Frames <= 0 && info.Duration > 0 && info.FPS > 0 {
		info.Frames = int(math.Round(info.Duration.Seconds() * info.FPS))
	}
	if st, err := os.Stat(path); err == nil {
		info.Size = st.Size()
	}
	if info.Width <= 0 || info.Height <= 0 {
		return Info{}, errors.New("未检测到视频流")
	}
	if info.FPS <= 0 {
		info.FPS = 25
	}
	return info, nil
}

func parseRate(s string) float64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	if i := strings.IndexByte(s, '/'); i >= 0 {
		num, err1 := strconv.ParseFloat(s[:i], 64)
		den, err2 := strconv.ParseFloat(s[i+1:], 64)
		if err1 != nil || err2 != nil || den == 0 {
			return 0
		}
		return num / den
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return v
}

func parseSeconds(s string) time.Duration {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || v <= 0 {
		return 0
	}
	return time.Duration(v * float64(time.Second))
}

// EstimateCount returns how many images a select-every-Nth-frame pass yields
// for a video with totalFrames frames.
func EstimateCount(totalFrames, interval int) int {
	if totalFrames <= 0 || interval <= 0 {
		return 0
	}
	return (totalFrames-1)/interval + 1
}

// ExtractOptions configures a frame-extraction run.
type ExtractOptions struct {
	FFmpeg   string
	Input    string
	OutRoot  string
	Interval int
	Format   string        // output image extension: png, jpg, gif, bmp, tiff, webp
	Quality  int           // JPEG (1-31) or WebP (0-100) quality; 0 = format default
	Total    time.Duration // source duration, used for progress; 0 = unknown
	Frames   int           // source frame count, progress fallback when Total is 0
}

// ImageFormats lists the output extensions the extractor can write. All of them
// are produced by ffmpeg's image2 muxer; WebP additionally needs libwebp.
var ImageFormats = []string{"png", "jpg", "gif", "bmp", "tiff", "webp"}

// normalizeExt maps user/config aliases onto a canonical image extension.
func normalizeExt(s string) string {
	e := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(s), "."))
	switch e {
	case "", "png":
		return "png"
	case "jpeg", "jpe", "jpg":
		return "jpg"
	case "tif", "tiff":
		return "tiff"
	}
	for _, f := range ImageFormats {
		if e == f {
			return e
		}
	}
	return "png"
}

// Progress is reported at most ~10 times per second during extraction.
type Progress struct {
	Ratio float32 // 0..1, -1 when unknown
	Done  int
}

// Result lists the directory created for a run and the images inside it.
type Result struct {
	Dir   string
	Files []string
}

// Extract selects every Interval-th frame and writes it into an "images"
// sub-directory of OutRoot (created if missing, reused otherwise). Partial
// results are returned alongside a cancellation error.
func Extract(ctx context.Context, o ExtractOptions, progress func(Progress)) (Result, error) {
	if o.Interval < 1 {
		o.Interval = 1
	}
	if o.Quality <= 0 {
		switch normalizeExt(o.Format) {
		case "jpg":
			o.Quality = 2 // ffmpeg qscale: 2 is visually lossless
		case "webp":
			o.Quality = 80
		}
	}
	root, err := filepath.Abs(o.OutRoot)
	if err != nil {
		return Result{}, err
	}
	out := filepath.Join(root, "images")
	if err := os.MkdirAll(out, 0o755); err != nil {
		return Result{}, fmt.Errorf("创建输出目录失败：%w", err)
	}
	// ffmpeg numbers frames sequentially, so it writes into a temporary hidden
	// sub-directory; afterwards the frames are renamed to wall-clock timestamps
	// directly inside out (one millisecond apart, keeping them unique and in
	// order). Cancelling still moves whatever was produced so far.
	tmp, err := os.MkdirTemp(out, ".easybz-tmp-")
	if err != nil {
		return Result{}, fmt.Errorf("创建输出目录失败：%w", err)
	}
	defer os.RemoveAll(tmp)

	runStart := time.Now()
	args := extractArgs(o, tmp, frameModeArgs(o.FFmpeg))
	cmd := exec.CommandContext(ctx, o.FFmpeg, args...)
	noWindow(cmd)
	var stderr tailBuffer
	stderr.max = 8192
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return Result{Dir: out}, err
	}
	if err := cmd.Start(); err != nil {
		return Result{Dir: out}, err
	}

	go readProgress(stdout, o.Total.Seconds(), EstimateCount(o.Frames, o.Interval), progress)

	waitErr := cmd.Wait()
	raw := gather(tmp, o.Format) // ReadDir order == frame order
	res, renameErr := renameTimed(raw.Files, out, runStart, o.Format)
	if renameErr != nil {
		return res, fmt.Errorf("重命名输出图片失败：%w", renameErr)
	}
	if ctx.Err() != nil {
		return res, ctx.Err()
	}
	if waitErr != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = waitErr.Error()
		}
		return res, fmt.Errorf("ffmpeg 执行失败：%s", msg)
	}
	return res, nil
}

func extractArgs(o ExtractOptions, dir string, fpsMode []string) []string {
	format := normalizeExt(o.Format)
	pattern := filepath.Join(dir, "frame_%06d."+format)
	args := []string{
		"-hide_banner", "-nostdin", "-loglevel", "error", "-y",
		"-i", o.Input,
		"-vf", fmt.Sprintf("select=not(mod(n\\,%d))", o.Interval),
	}
	args = append(args, fpsMode...)
	switch format {
	case "jpg":
		args = append(args, "-q:v", strconv.Itoa(o.Quality))
	case "webp":
		// WebP has no image2 encoder preset; ask for libwebp and use its
		// 0-100 quality option rather than ffmpeg's qscale.
		args = append(args, "-c:v", "libwebp", "-quality", strconv.Itoa(o.Quality))
	}
	// Force the image2 muxer so gif/webp write one file per frame instead of an
	// animated single file.
	args = append(args, "-f", "image2", "-progress", "pipe:1", "-nostats", pattern)
	return args
}

var (
	fpsModeOnce sync.Once
	fpsMode     []string
)

// frameModeArgs picks the variable-frame-rate flag matching the installed
// ffmpeg. -fps_mode arrived in 5.1; older builds need -vsync vfr.
func frameModeArgs(ffmpeg string) []string {
	fpsModeOnce.Do(func() {
		fpsMode = []string{"-vsync", "vfr"}
		cmd := exec.Command(ffmpeg, "-version")
		noWindow(cmd)
		out, err := cmd.Output()
		if err != nil {
			return
		}
		re := regexp.MustCompile(`ffmpeg version (\d+)\.(\d+)`)
		m := re.FindSubmatch(out)
		if len(m) != 3 {
			return
		}
		major, _ := strconv.Atoi(string(m[1]))
		minor, _ := strconv.Atoi(string(m[2]))
		if major > 5 || (major == 5 && minor >= 1) {
			fpsMode = []string{"-fps_mode", "passthrough"}
		}
	})
	return fpsMode
}

func readProgress(r io.Reader, total float64, expected int, cb func(Progress)) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	last := time.Time{}
	done := 0
	ratio := float32(0)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		switch key {
		case "frame":
			if n, err := strconv.Atoi(val); err == nil {
				done = n
			}
		case "out_time_us":
			us, err := strconv.ParseInt(val, 10, 64)
			if err != nil {
				continue
			}
			switch {
			case total > 0:
				ratio = float32(float64(us) / 1e6 / total)
			case expected > 0:
				ratio = float32(done) / float32(expected)
			default:
				continue
			}
			if ratio > 1 {
				ratio = 1
			}
			if cb != nil && time.Since(last) >= 100*time.Millisecond {
				last = time.Now()
				cb(Progress{Ratio: ratio, Done: done})
			}
		}
	}
	// Report the last observed ratio; the caller decides whether completion
	// means it should snap to 1 (success) or keep the partial value (cancel).
	if cb != nil {
		cb(Progress{Ratio: ratio, Done: done})
	}
}

type tailBuffer struct {
	buf []byte
	max int
}

func (t *tailBuffer) Write(p []byte) (int, error) {
	t.buf = append(t.buf, p...)
	if t.max > 0 && len(t.buf) > t.max {
		t.buf = append(t.buf[:0], t.buf[len(t.buf)-t.max:]...)
	}
	return len(p), nil
}

func (t *tailBuffer) String() string { return strings.TrimSpace(string(t.buf)) }

func sanitizeBase(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Map(func(r rune) rune {
		switch r {
		case '<', '>', ':', '"', '/', '\\', '|', '?', '*', '%':
			return '_'
		}
		if r < 0x20 {
			return -1
		}
		return r
	}, s)
	s = strings.Trim(s, " .")
	if s == "" {
		return "video"
	}
	return s
}

// timestampName formats a time as a filesystem-safe 17-digit string:
// yyyyMMddHHmmssSSS (millisecond precision, no separators).
func timestampName(t time.Time) string {
	return t.Format("20060102150405") + fmt.Sprintf("%03d", t.Nanosecond()/int(time.Millisecond))
}

// renameTimed moves each source frame into outDir as <timestamp><ext>, where
// consecutive frames are assigned successive milliseconds starting at start.
// The order of files maps to frame order; existing names are skipped so no
// image is overwritten.
func renameTimed(files []string, outDir string, start time.Time, format string) (Result, error) {
	res := Result{Dir: outDir}
	ext := "." + normalizeExt(format)
	t := start
	for _, src := range files {
		var dst string
		for {
			dst = filepath.Join(outDir, timestampName(t)+ext)
			if _, err := os.Stat(dst); os.IsNotExist(err) {
				break
			}
			t = t.Add(time.Millisecond)
		}
		if err := os.Rename(src, dst); err != nil {
			return res, err
		}
		res.Files = append(res.Files, dst)
		t = t.Add(time.Millisecond)
	}
	return res, nil
}

func gather(dir string, format string) Result {
	res := Result{Dir: dir}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return res
	}
	want := "." + normalizeExt(format)
	for _, e := range entries {
		if e.IsDir() || strings.ToLower(filepath.Ext(e.Name())) != want {
			continue
		}
		res.Files = append(res.Files, filepath.Join(dir, e.Name()))
	}
	return res
}
