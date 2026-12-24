package ui

import (
	"os"
	"path/filepath"
	"testing"

	"gioui.org/widget/material"

	"github.com/EasySI/EasyBZ/internal/session"
)

// TestImportOwnWorkspaceRoot covers picking the open workspace's own folder in
// the import dialog: its images must be imported instead of silently reopening
// the same workspace.
func TestImportOwnWorkspaceRoot(t *testing.T) {
	tmp := t.TempDir()
	root := filepath.Join(tmp, "pics")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	writeTestPNG(t, filepath.Join(root, "wall.png"))

	s, err := session.Create(root, "aaaa", "", true)
	if err != nil {
		t.Fatal(err)
	}
	u := New(material.NewTheme())
	u.sess = s
	u.mode = ModeDetection

	u.openOrImportFolder(root)
	if len(u.sess.Records) != 1 {
		t.Fatalf("expected the folder's image to be imported, got %d records", len(u.sess.Records))
	}

	// Repeating the import must not duplicate the image already in images/.
	u.openOrImportFolder(root)
	u.openOrImportFolder(root)
	if len(u.sess.Records) != 1 {
		t.Fatalf("re-import duplicated images: %d records", len(u.sess.Records))
	}
}

// TestImportSiblingFolder keeps the ordinary import path covered.
func TestImportSiblingFolder(t *testing.T) {
	tmp := t.TempDir()
	wsDir := filepath.Join(tmp, "ws")
	src := filepath.Join(tmp, "src")
	for _, d := range []string{wsDir, src} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeTestPNG(t, filepath.Join(src, "a.png"))

	s, err := session.Create(wsDir, "ws", "", true)
	if err != nil {
		t.Fatal(err)
	}
	u := New(material.NewTheme())
	u.sess = s
	u.openOrImportFolder(src)
	if len(u.sess.Records) != 1 {
		t.Fatalf("normal import failed: %d records", len(u.sess.Records))
	}
}
