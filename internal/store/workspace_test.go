package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/EasySI/EasyBZ/internal/domain"
)

func TestWorkspaceInitAndLoad(t *testing.T) {
	ws, err := NewWorkspace(filepath.Join(t.TempDir(), "demo"))
	if err != nil {
		t.Fatal(err)
	}

	p := domain.NewProject("demo", ImagesDir, domain.ImageModeCopy)
	if err := ws.Init(p); err != nil {
		t.Fatalf("init: %v", err)
	}
	for _, dir := range []string{ImagesDir, AnnotationsDir, MasksDir} {
		if _, err := os.Stat(ws.Dir(dir)); err != nil {
			t.Fatalf("%s dir: %v", dir, err)
		}
	}
	// Directories the app does not use must not be created.
	for _, dir := range []string{"thumbnails", "backups", "exports", "logs"} {
		if _, err := os.Stat(ws.Dir(dir)); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("%s dir should not be created (stat err = %v)", dir, err)
		}
	}

	got, err := ws.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if got.Name != "demo" || got.SchemaVersion != domain.SchemaVersion {
		t.Fatalf("unexpected project: %+v", got)
	}

	if err := ws.Init(p); !errors.Is(err, ErrProjectExists) {
		t.Fatalf("second init error = %v, want ErrProjectExists", err)
	}
}
