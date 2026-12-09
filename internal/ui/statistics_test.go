package ui

import (
	"os"
	"path/filepath"
	"testing"

	"gioui.org/widget/material"

	"github.com/EasySI/EasyBZ/internal/session"
)

func newStatsSession(t *testing.T) *session.Session {
	t.Helper()
	tmp := t.TempDir()
	src := filepath.Join(tmp, "src")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	writeTestPNG(t, filepath.Join(src, "frame.png"))
	s, err := session.Create(filepath.Join(tmp, "ws"), "统计项目", src, true)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// TestStatisticsNavigation verifies the stats page is reachable from the
// workspace and that the title-bar back arrow returns to it.
func TestStatisticsNavigation(t *testing.T) {
	u := New(material.NewTheme())

	// Without a session, opening statistics is a no-op.
	u.openStatistics()
	if u.screen == ScreenStatistics {
		t.Fatal("statistics opened without a session")
	}

	u.sess = newStatsSession(t)
	u.screen = ScreenWorkspace
	u.stats = &statsData{} // stale snapshot that must be dropped

	u.openStatistics()
	if u.screen != ScreenStatistics {
		t.Fatalf("screen = %v, want ScreenStatistics", u.screen)
	}
	if u.stats != nil {
		t.Fatal("openStatistics should reset the cached snapshot")
	}

	u.titleBack()
	if u.screen != ScreenWorkspace {
		t.Fatalf("titleBack from stats: screen = %v, want ScreenWorkspace", u.screen)
	}

	// From the workspace the back arrow still goes to the welcome screen.
	u.titleBack()
	if u.screen != ScreenWelcome {
		t.Fatalf("titleBack from workspace: screen = %v, want ScreenWelcome", u.screen)
	}
}
