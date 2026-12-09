package video

import (
	"context"
	"fmt"
	"image"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Frame is one decoded preview frame. Exactly one of Image (data), Done (end of
// stream) or Err is meaningful per update.
type Frame struct {
	Image *image.RGBA
	At    time.Duration
	Done  bool
	Err   error
	Gen   uint64
}

// Player streams RGBA frames from ffmpeg for the in-app preview. It keeps only
// the newest frame (a single-slot mailbox) so a slow UI never builds a backlog.
type Player struct {
	cmd    *exec.Cmd
	cancel context.CancelFunc
	closed atomic.Bool
	once   sync.Once

	mu     sync.Mutex
	latest Frame
	has    bool
	gen    uint64

	// Notify wakes the UI after each frame. Set before playback starts.
	Notify func()
}

// StartPlayer launches ffmpeg at position at. width/height must match the
// scaled output size reported by PreviewSize.
func StartPlayer(ffmpeg, input string, width, height int, fps float64, at time.Duration) (*Player, error) {
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("无效的预览尺寸 %dx%d", width, height)
	}
	if fps <= 0 {
		fps = 10
	}
	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, ffmpeg, playerArgs(input, width, height, fps, at)...)
	noWindow(cmd)
	cmd.Stderr = io.Discard
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		cancel()
		return nil, err
	}
	p := &Player{cmd: cmd, cancel: cancel}
	go p.pump(stdout, at, fps, width, height)
	return p, nil
}

func playerArgs(input string, width, height int, fps float64, at time.Duration) []string {
	return []string{
		"-hide_banner", "-nostdin", "-loglevel", "error",
		"-re", "-ss", seconds(at),
		"-i", input,
		"-an", "-sn",
		"-vf", fmt.Sprintf("fps=%s,scale=%d:%d", trimFloat(fps), width, height),
		"-f", "rawvideo", "-pix_fmt", "rgba",
		"pipe:1",
	}
}

func (p *Player) pump(r io.Reader, at time.Duration, fps float64, w, h int) {
	frameDur := time.Duration(float64(time.Second) / fps)
	for i := 0; ; i++ {
		// Decode straight into the frame's own pixels. paint.NewImageOp requires
		// an immutable backing image, so frames cannot share a reusable buffer;
		// reading directly into img.Pix still drops the intermediate buffer and
		// the full-frame copy the previous implementation paid per frame.
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		if _, err := io.ReadFull(r, img.Pix); err != nil {
			if !p.closed.Load() {
				p.store(Frame{Done: true, At: at + time.Duration(i)*frameDur})
			}
			return
		}
		if p.closed.Load() {
			return
		}
		p.store(Frame{Image: img, At: at + time.Duration(i)*frameDur})
	}
}

func (p *Player) store(f Frame) {
	p.mu.Lock()
	p.gen++
	f.Gen = p.gen
	p.latest = f
	p.has = true
	p.mu.Unlock()
	if p.Notify != nil {
		p.Notify()
	}
}

// Latest returns the newest frame and whether anything has arrived yet.
func (p *Player) Latest() (Frame, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.latest, p.has
}

// Close stops ffmpeg and waits for it to exit. Safe to call more than once.
func (p *Player) Close() {
	p.once.Do(func() {
		p.closed.Store(true)
		p.cancel()
		if p.cmd.Process != nil {
			_ = p.cmd.Process.Kill()
		}
		_ = p.cmd.Wait()
	})
}

// GrabFrame decodes a single frame at position at, used for the paused preview
// and for seeking while stopped.
func GrabFrame(ffmpeg, input string, at time.Duration, width, height int) (*image.RGBA, error) {
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("无效的预览尺寸 %dx%d", width, height)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	args := []string{
		"-hide_banner", "-nostdin", "-loglevel", "error",
		"-ss", seconds(at), "-i", input,
		"-frames:v", "1", "-an", "-sn",
		"-vf", fmt.Sprintf("scale=%d:%d", width, height),
		"-f", "rawvideo", "-pix_fmt", "rgba", "pipe:1",
	}
	cmd := exec.CommandContext(ctx, ffmpeg, args...)
	noWindow(cmd)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("取帧失败：%s", msg)
	}
	if len(out) < width*height*4 {
		return nil, fmt.Errorf("取帧失败：数据不完整")
	}
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	copy(img.Pix, out[:width*height*4])
	return img, nil
}

// PreviewSize scales w×h down so the longest side is at most maxSide. It never
// upscales and clamps to a minimum of 2 pixels.
func PreviewSize(w, h, maxSide int) (int, int) {
	if w <= 0 || h <= 0 {
		return 2, 2
	}
	if maxSide <= 0 || (w <= maxSide && h <= maxSide) {
		return max(w, 2), max(h, 2)
	}
	scale := float64(maxSide) / float64(w)
	if h > w {
		scale = float64(maxSide) / float64(h)
	}
	nw := max(int(float64(w)*scale+0.5), 2)
	nh := max(int(float64(h)*scale+0.5), 2)
	return nw, nh
}

// PreviewFPS caps the preview rate to keep CPU and pipe bandwidth reasonable.
func PreviewFPS(fps float64) float64 {
	if fps <= 0 {
		return 10
	}
	if fps > 12 {
		return 12
	}
	if fps < 1 {
		return 1
	}
	return fps
}

func seconds(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	return strconv.FormatFloat(d.Seconds(), 'f', 3, 64)
}

func trimFloat(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}
