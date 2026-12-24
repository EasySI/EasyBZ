package ui

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"gioui.org/gpu/headless"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"github.com/EasySI/EasyBZ/internal/domain"
	"github.com/EasySI/EasyBZ/internal/session"
	"github.com/EasySI/EasyBZ/internal/store"
	"github.com/EasySI/EasyBZ/internal/video"
)

// demoSession builds an in-memory session with realistic figures so the
// statistics and export screens render fully in headless screenshots.
func demoSession(t *testing.T) *session.Session {
	t.Helper()
	ws, err := store.NewWorkspace(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	proj := domain.NewProject("城市道路检测数据集", "images", domain.ImageModeReference)
	labels := []struct{ name, col, hot string }{
		{"person", "#f59e0b", "1"}, {"car", "#3b82f6", "2"}, {"bicycle", "#10b981", "3"},
		{"traffic_light", "#ef4444", "4"}, {"bus", "#8b5cf6", "5"}, {"dog", "#ec4899", "6"},
	}
	for _, l := range labels {
		proj.Labels = append(proj.Labels, domain.Label{Name: l.name, Color: l.col, Hotkey: l.hot})
	}
	per := []int{208, 160, 120, 90, 60, 30}
	recs := make([]*domain.ImageRecord, 0, 300)
	for i := 0; i < 300; i++ {
		rec := domain.NewImageRecord(fmt.Sprintf("images/frame_%06d.jpg", i+1), 1920, 1080)
		switch {
		case i < 208:
			rec.Status = domain.StatusDone
			for k, lim := range per {
				if i >= lim {
					continue
				}
				pts := []domain.Point{{X: 100, Y: 100}, {X: 300, Y: 400}}
				rec.Annotations = append(rec.Annotations,
					domain.NewAnnotation(fmt.Sprintf("a%d", k), domain.ShapeRectangle, labels[k].name, pts))
			}
		case i < 216:
			rec.Status = domain.StatusInProgress
			rec.Annotations = append(rec.Annotations,
				domain.NewAnnotation("a0", domain.ShapeRectangle, "person",
					[]domain.Point{{X: 100, Y: 100}, {X: 300, Y: 400}}))
		}
		recs = append(recs, rec)
	}
	return &session.Session{WS: ws, Project: proj, Records: recs, Index: 0}
}

// seedRecents pins the welcome page's recent-workspace list to friendly,
// machine-independent entries so screenshots never expose the developer's own
// folder paths. The summaries are cached directly, so no disk access happens.
func seedRecents(view *UI) {
	entries := []struct {
		path, title string
		total, done int
		annos       int
		updated     string
	}{
		{"/home/user/EasyBZ/城市道路检测数据集", "城市道路检测数据集", 300, 208, 676, "12-09 14:32"},
		{"/home/user/EasyBZ/工厂零件分割标注", "工厂零件分割标注", 120, 96, 412, "12-08 19:10"},
		{"/home/user/EasyBZ/停车场车辆统计", "停车场车辆统计", 80, 80, 233, "12-07 10:05"},
	}
	view.cfg.RecentProjects = view.cfg.RecentProjects[:0]
	for _, e := range entries {
		view.cfg.RecentProjects = append(view.cfg.RecentProjects, e.path)
		view.recentCache[e.path] = recentInfo{
			title: e.title, total: e.total, done: e.done, annos: e.annos,
			ok: true, updated: e.updated,
		}
	}
}

// TestScreenshots renders the UI headlessly into PNGs for visual inspection.
// It only runs when EASYBZ_SHOTS is set.
func TestScreenshots(t *testing.T) {
	if os.Getenv("EASYBZ_SHOTS") == "" {
		t.Skip("set EASYBZ_SHOTS=1 to render screenshots")
	}
	const W, H = 1440, 900

	win, err := headless.NewWindow(W, H)
	if err != nil {
		t.Fatalf("headless window: %v", err)
	}
	defer win.Release()

	theme := material.NewTheme()
	view := New(theme)
	demo := demoSession(t)

	shot := func(name string, setup func()) {
		if setup != nil {
			setup()
		}
		var ops op.Ops
		gtx := layout.Context{
			Ops:         &ops,
			Constraints: layout.Exact(image.Pt(W, H)),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		}
		view.Layout(gtx)
		if err := win.Frame(&ops); err != nil {
			t.Fatalf("frame %s: %v", name, err)
		}
		img := image.NewRGBA(image.Rect(0, 0, W, H))
		if err := win.Screenshot(img); err != nil {
			t.Fatalf("screenshot %s: %v", name, err)
		}
		f, err := os.Create("/tmp/shot_" + name + ".png")
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
		f.Close()
		t.Logf("wrote /tmp/shot_%s.png", name)
	}

	shot("01-welcome", func() {
		view.screen = ScreenWelcome
		view.modal = ModalNone
		view.dark = false
		view.sess = nil
		seedRecents(view)
	})
	shot("02-new-project", func() {
		view.screen = ScreenWorkspace
		view.mode = ModeDetection
		view.modal = ModalNewProject
	})
	shot("03-main-detection", func() {
		view.screen = ScreenWorkspace
		view.mode = ModeDetection
		view.modal = ModalNone
		view.sess = nil
	})
	shot("04-main-segmentation", func() {
		view.screen = ScreenWorkspace
		view.mode = ModeSegmentation
		view.modal = ModalNone
	})
	shot("05-main-dark-mask", func() {
		view.screen = ScreenWorkspace
		view.mode = ModeMask
		view.dark = true
		view.modal = ModalNone
	})
	shot("06-label-manager", func() {
		view.dark = false
		view.screen = ScreenWorkspace
		view.mode = ModeDetection
		view.modal = ModalLabel
	})
	shot("07-import", func() {
		view.modal = ModalImport
	})
	shot("08-export", func() {
		view.sess = demo
		view.screen = ScreenStatistics
		view.mode = ModeDetection
		view.modal = ModalExport
	})
	shot("09-statistics", func() {
		view.modal = ModalNone
		view.screen = ScreenStatistics
	})
	shot("10-settings", func() {
		view.sess = nil
		view.screen = ScreenWorkspace
		view.modal = ModalSettings
	})
	shot("11-shortcuts", func() {
		view.modal = ModalShortcuts
	})
	shot("12-ai-assist", func() {
		view.modal = ModalAI
	})
	shot("13-about", func() {
		view.screen = ScreenWelcome
		view.modal = ModalAbout
	})
	shot("14-crop-saved", func() {
		view.screen = ScreenWorkspace
		view.mode = ModeDetection
		view.modal = ModalSaved
		view.saved = savedImageInfo{path: "/home/user/EasyBZ/城市道路检测数据集/images/202612081857483660.png"}
	})
	shot("15-base64", func() {
		dir := t.TempDir()
		// A small solid image is enough to exercise the Data URI dialog.
		img := image.NewRGBA(image.Rect(0, 0, 64, 40))
		for i := range img.Pix {
			img.Pix[i] = 0xcc
		}
		img.Set(1, 1, color.RGBA{R: 0x3b, G: 0x82, B: 0xf6, A: 0xff})
		path := filepath.Join(dir, "sample.png")
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
		f.Close()
		view.startBase64(path, "sample.png")
	})
	shot("16-video-to-images", func() {
		view.dark = false
		view.sess = nil
		view.modal = ModalNone
		view.screen = ScreenVideo
		view.ensureVideoEditors()
		v := &view.vid
		v.toolChecked = true
		v.tools = video.Tools{FFmpeg: "ffmpeg", FFprobe: "ffprobe"}
		v.toolErr = nil
		v.path = "/home/user/Videos/城市道路监控.mp4"
		v.infoOK = true
		v.info = video.Info{Path: v.path, Width: 1920, Height: 1080, FPS: 30,
			Duration: 133 * time.Second, Frames: 3990, Size: 96_000_000}
		v.pos = 48 * time.Second
		if img, ok := view.scenes["street"]; ok {
			v.frame = img
			v.hasFrame = true
		}
		view.ed("video.interval").SetText("90")
		view.setSel("video.fmt", 0)
		v.outFor = v.path
		v.outDir = "/home/user/Videos/images"
		view.ed("video.outdir").SetText("/home/user/Videos")
		thumbs := []string{"thumb1", "thumb2", "thumb3", "thumb4"}
		start := time.Date(2026, 12, 9, 16, 3, 15, 412_000_000, time.Local)
		v.files = v.files[:0]
		for i := 0; i < 45; i++ {
			t := start.Add(time.Duration(i) * time.Millisecond)
			name := t.Format("20060102150405") +
				fmt.Sprintf("%03d", t.Nanosecond()/int(time.Millisecond)) + ".png"
			p := filepath.Join(v.outDir, name)
			if img, ok := view.scenes[thumbs[i%len(thumbs)]]; ok {
				view.thumbs[p] = img
			}
			v.files = append(v.files, videoFile{path: p, name: name,
				at: time.Duration(i) * 3 * time.Second})
		}
	})
	shot("17-image-convert", func() {
		view.dark = false
		view.sess = nil
		view.modal = ModalNone
		view.screen = ScreenImageConv
		view.ensureConvertEditors()
		v := &view.conv
		v.path = "/home/user/Pictures/城市道路照片.jpg"
		v.infoOK = true
		v.width, v.height = 1920, 1080
		v.size = 2_400_000
		v.srcFmt = "JPEG"
		if img, ok := view.scenes["street"]; ok {
			view.imgs[v.path] = img
		}
		view.ed("conv.name").SetText("城市道路照片")
		view.ed("conv.outdir").SetText("/home/user/Pictures/converted")
		view.setSel("conv.fmt", 0)
	})
}
