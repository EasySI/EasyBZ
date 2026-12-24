package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/EasySI/EasyBZ/internal/domain"
)

const (
	ProjectFileName = "project.easybz"
	ImagesDir       = "images"
	AnnotationsDir  = "annotations"
	MasksDir        = "masks"
)

var (
	ErrProjectExists     = errors.New("workspace project already exists")
	ErrUnsupportedSchema = errors.New("unsupported project schema version")
)

// Workspace is a directory containing a project manifest and its data.
type Workspace struct {
	Root string
}

func NewWorkspace(root string) (*Workspace, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	return &Workspace{Root: abs}, nil
}

func (w *Workspace) ProjectPath() string {
	return filepath.Join(w.Root, ProjectFileName)
}

func (w *Workspace) Dir(name string) string {
	return filepath.Join(w.Root, name)
}

// Init creates the workspace directory layout and writes the project manifest.
func (w *Workspace) Init(p *domain.Project) error {
	if _, err := os.Stat(w.ProjectPath()); err == nil {
		return ErrProjectExists
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	// Only the directories the app actually reads or writes are created.
	// Older workspaces may still contain thumbnails/, backups/, exports/ and
	// logs/; those are unused and safe to delete.
	for _, dir := range []string{
		ImagesDir, AnnotationsDir, MasksDir,
	} {
		if err := os.MkdirAll(w.Dir(dir), 0o755); err != nil {
			return fmt.Errorf("create %s: %w", dir, err)
		}
	}

	if p.SchemaVersion == 0 {
		p.SchemaVersion = domain.SchemaVersion
	}
	return WriteJSONAtomic(w.ProjectPath(), p)
}

func (w *Workspace) Load() (*domain.Project, error) {
	data, err := os.ReadFile(w.ProjectPath())
	if err != nil {
		return nil, err
	}
	var p domain.Project
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("decode project: %w", err)
	}
	if p.SchemaVersion > domain.SchemaVersion {
		return nil, ErrUnsupportedSchema
	}
	return &p, nil
}

func (w *Workspace) Save(p *domain.Project) error {
	return WriteJSONAtomic(w.ProjectPath(), p)
}
