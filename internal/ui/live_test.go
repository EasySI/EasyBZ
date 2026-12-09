package ui

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"gioui.org/widget/material"

	"github.com/EasySI/EasyBZ/internal/domain"
	"github.com/EasySI/EasyBZ/internal/session"
)

func writeTestPNG(t *testing.T, path string) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 40, 30))
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		t.Fatal(err)
	}
	f.Close()
}

// TestPruneRecents verifies recent workspaces that were deleted (or lost their
// project manifest) disappear instead of lingering as "无法读取" cards.
func TestPruneRecents(t *testing.T) {
	tmp := t.TempDir()
	live := filepath.Join(tmp, "live")
	if _, err := session.Create(live, "保留", "", true); err != nil {
		t.Fatal(err)
	}
	noProject := filepath.Join(tmp, "noproject")
	if err := os.MkdirAll(noProject, 0o755); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(tmp, "missing")

	u := New(material.NewTheme())
	u.cfg.RecentProjects = []string{live, noProject, missing}
	u.recentCache[live] = recentInfo{title: "保留", ok: true}
	u.recentCache[noProject] = recentInfo{title: "无工程", ok: false}
	u.recentCache[missing] = recentInfo{title: "已删除", ok: false}

	u.pruneRecents()

	if got := u.cfg.RecentProjects; len(got) != 1 || got[0] != live {
		t.Fatalf("recent = %v, want [%s]", got, live)
	}
	if _, ok := u.recentCache[noProject]; ok {
		t.Errorf("cache kept pruned path %s", noProject)
	}
	if _, ok := u.recentCache[missing]; ok {
		t.Errorf("cache kept pruned path %s", missing)
	}
	if _, ok := u.recentCache[live]; !ok {
		t.Errorf("cache dropped live path %s", live)
	}
}

// TestLiveSpec verifies the workspace view model is derived from the session
// rather than the bundled demo data.
func TestLiveSpec(t *testing.T) {
	tmp := t.TempDir()
	src := filepath.Join(tmp, "src")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	writeTestPNG(t, filepath.Join(src, "frame.png"))

	s, err := session.Create(filepath.Join(tmp, "ws"), "我的项目", src, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.AddAnnotation(domain.NewAnnotation("", domain.ShapeRectangle, "object",
		[]domain.Point{{X: 2, Y: 2}, {X: 20, Y: 18}})); err != nil {
		t.Fatal(err)
	}

	u := New(material.NewTheme())
	u.sess = s
	u.mode = ModeDetection

	spec := u.liveSpec()
	if spec.project != "我的项目" {
		t.Errorf("project = %q", spec.project)
	}
	if spec.fileName != "frame.png" {
		t.Errorf("fileName = %q", spec.fileName)
	}
	if spec.countBadge != "1 / 1" {
		t.Errorf("countBadge = %q", spec.countBadge)
	}
	if spec.dims != "40 × 30" {
		t.Errorf("dims = %q", spec.dims)
	}
	if len(spec.rows) != 1 {
		t.Errorf("rows = %d, want 1", len(spec.rows))
	}
	if len(spec.thumbs) != 1 {
		t.Errorf("thumbs = %d, want 1", len(spec.thumbs))
	}

	sd := u.computeStats()
	if sd.total != 1 || sd.annos != 1 || sd.inprog != 1 {
		t.Errorf("stats = %+v", sd)
	}
}
