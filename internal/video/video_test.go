package video

import (
	"strings"
	"testing"
	"time"
)

func TestParseRate(t *testing.T) {
	cases := map[string]float64{
		"30000/1001": 29.970,
		"25/1":       25,
		"0/0":        0,
		"24":         24,
		"":           0,
		"abc":        0,
	}
	for in, want := range cases {
		got := parseRate(in)
		if want == 0 {
			if got != 0 {
				t.Errorf("parseRate(%q) = %v, want 0", in, got)
			}
			continue
		}
		if diff := got - want; diff > 0.01 || diff < -0.01 {
			t.Errorf("parseRate(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestParseProbeFallsBackToFrameRate(t *testing.T) {
	data := []byte(`{
		"streams":[{"width":1920,"height":1080,"avg_frame_rate":"0/0",
			"r_frame_rate":"30000/1001","nb_frames":"N/A","duration":"10.0"}],
		"format":{"duration":"10.0"}
	}`)
	info, err := parseProbe("clip.mp4", data)
	if err != nil {
		t.Fatal(err)
	}
	if info.Width != 1920 || info.Height != 1080 {
		t.Errorf("size = %dx%d", info.Width, info.Height)
	}
	if info.FPS < 29.9 || info.FPS > 30.0 {
		t.Errorf("fps = %v, want ~29.97", info.FPS)
	}
	if info.Duration != 10*time.Second {
		t.Errorf("duration = %v", info.Duration)
	}
	if info.Frames != 300 {
		t.Errorf("frames = %d, want 300 (duration*fps)", info.Frames)
	}
}

func TestParseProbeUsesNbFrames(t *testing.T) {
	data := []byte(`{"streams":[{"width":640,"height":360,"avg_frame_rate":"24/1",
		"r_frame_rate":"24/1","nb_frames":"240","duration":"10.0"}]}`)
	info, err := parseProbe("clip.mkv", data)
	if err != nil {
		t.Fatal(err)
	}
	if info.Frames != 240 {
		t.Errorf("frames = %d, want 240", info.Frames)
	}
}

func TestParseProbeRejectsAudioOnly(t *testing.T) {
	if _, err := parseProbe("clip.m4a", []byte(`{"streams":[]}`)); err == nil {
		t.Fatal("expected error for missing video stream")
	}
}

func TestEstimateCount(t *testing.T) {
	cases := []struct{ frames, interval, want int }{
		{100, 5, 20},
		{99, 5, 20},
		{1, 5, 1},
		{0, 5, 0},
		{100, 0, 0},
	}
	for _, c := range cases {
		if got := EstimateCount(c.frames, c.interval); got != c.want {
			t.Errorf("EstimateCount(%d,%d) = %d, want %d", c.frames, c.interval, got, c.want)
		}
	}
}

func TestExtractArgs(t *testing.T) {
	o := ExtractOptions{
		Input:    "/tmp/clip.mp4",
		Interval: 5,
		Format:   "jpeg",
		Quality:  2,
	}
	args := extractArgs(o, "/tmp/out", []string{"-fps_mode", "passthrough"})
	joined := strings.Join(args, " ")
	for _, want := range []string{
		"select=not(mod(n\\,5))",
		"-fps_mode passthrough",
		"-q:v 2",
		"-f image2",
		"-progress pipe:1",
		"/tmp/out/frame_%06d.jpg",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("args missing %q: %v", want, args)
		}
	}

	png := strings.Join(extractArgs(ExtractOptions{Input: "a.mov", Interval: 1}, "/o", nil), " ")
	if !strings.Contains(png, "frame_%06d.png") {
		t.Errorf("png pattern missing: %s", png)
	}
	if strings.Contains(png, "-q:v") {
		t.Errorf("png run should not set JPEG quality: %s", png)
	}

	webp := strings.Join(extractArgs(ExtractOptions{Input: "a.mov", Interval: 1, Format: "webp", Quality: 80}, "/o", nil), " ")
	for _, want := range []string{"-c:v libwebp", "-quality 80", "-f image2", "frame_%06d.webp"} {
		if !strings.Contains(webp, want) {
			t.Errorf("webp args missing %q: %s", want, webp)
		}
	}
}

func TestPlayerArgs(t *testing.T) {
	args := strings.Join(playerArgs("/v/a.mp4", 640, 360, 12, 1500*time.Millisecond), " ")
	for _, want := range []string{"-re", "-ss 1.500", "fps=12,scale=640:360", "rawvideo", "rgba"} {
		if !strings.Contains(args, want) {
			t.Errorf("player args missing %q: %s", want, args)
		}
	}
}

func TestPreviewSize(t *testing.T) {
	if w, h := PreviewSize(1920, 1080, 1280); w != 1280 || h != 720 {
		t.Errorf("PreviewSize(1920,1080,1280) = %dx%d", w, h)
	}
	if w, h := PreviewSize(640, 480, 1280); w != 640 || h != 480 {
		t.Errorf("PreviewSize should not upscale, got %dx%d", w, h)
	}
	if w, h := PreviewSize(1080, 1920, 1280); w != 720 || h != 1280 {
		t.Errorf("portrait PreviewSize = %dx%d", w, h)
	}
}

func TestPreviewFPS(t *testing.T) {
	if PreviewFPS(30) != 12 || PreviewFPS(8) != 8 || PreviewFPS(0) != 10 {
		t.Errorf("PreviewFPS caps incorrectly")
	}
}

func TestReadProgressFinal(t *testing.T) {
	in := strings.NewReader("frame=10\nout_time_us=5000000\nprogress=continue\nframe=20\nprogress=end\n")
	var got []Progress
	readProgress(in, 10, 40, func(p Progress) {
		got = append(got, p)
	})
	if len(got) == 0 {
		t.Fatal("no progress callbacks")
	}
	last := got[len(got)-1]
	// The reader reports the last observed ratio (5s of 10s), not a forced 1;
	// the caller decides whether success should snap progress to 100%.
	if last.Done != 20 || last.Ratio != float32(0.5) {
		t.Errorf("final progress = %+v", last)
	}
}

func TestTimestampName(t *testing.T) {
	got := timestampName(time.Date(2026, 12, 9, 14, 22, 52, 125*int(time.Millisecond), time.Local))
	if got != "20261209142252125" {
		t.Errorf("timestampName = %q, want 20261209142252125", got)
	}
	if len(got) != 17 {
		t.Errorf("timestampName length = %d, want 17", len(got))
	}
	for _, r := range got {
		if r < '0' || r > '9' {
			t.Fatalf("timestampName has non-digit %q: %s", r, got)
		}
	}
}

func TestSanitizeBase(t *testing.T) {
	if got := sanitizeBase("my:video?*"); got == "" || strings.ContainsAny(got, ":?*") {
		t.Errorf("sanitizeBase left unsafe chars: %q", got)
	}
	if got := sanitizeBase("   "); got != "video" {
		t.Errorf("empty base = %q, want video", got)
	}
}
