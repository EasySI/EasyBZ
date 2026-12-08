package store

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/EasySI/EasyBZ/internal/domain"
)

// ImageID derives a stable annotation file name from an image path.
func ImageID(imagePath string) string {
	sum := sha1.Sum([]byte(imagePath))
	return hex.EncodeToString(sum[:])[:16]
}

// AnnotationPath returns the JSON path that stores the record for id.
func (w *Workspace) AnnotationPath(id string) string {
	return filepath.Join(w.Dir(AnnotationsDir), id+".json")
}

// ResolveImage returns the on-disk absolute path of an image referenced by rec.
// Copied images are stored relative to the workspace; referenced images are
// absolute.
func (w *Workspace) ResolveImage(rec *domain.ImageRecord) string {
	if filepath.IsAbs(rec.Path) {
		return rec.Path
	}
	return filepath.Join(w.Root, filepath.FromSlash(rec.Path))
}

// LoadRecord reads annotations/<ImageID(path)>.json. It returns os.ErrNotExist
// when the image has never been annotated.
func (w *Workspace) LoadRecord(imagePath string) (*domain.ImageRecord, error) {
	return w.LoadRecordByID(ImageID(imagePath))
}

// LoadRecordByID reads the annotation document with the given id. It lets a
// session rebuild records that reference images outside the scanned image root.
func (w *Workspace) LoadRecordByID(id string) (*domain.ImageRecord, error) {
	data, err := os.ReadFile(w.AnnotationPath(id))
	if err != nil {
		return nil, err
	}
	var rec domain.ImageRecord
	if err := json.Unmarshal(data, &rec); err != nil {
		return nil, fmt.Errorf("decode record %s: %w", id, err)
	}
	return &rec, nil
}

// SaveRecord writes the record to its annotation JSON file atomically.
func (w *Workspace) SaveRecord(rec *domain.ImageRecord) error {
	if rec == nil || rec.Path == "" {
		return errors.New("record has no image path")
	}
	return WriteJSONAtomic(w.AnnotationPath(ImageID(rec.Path)), rec)
}

// DeleteRecord removes the annotation file for imagePath, if present.
func (w *Workspace) DeleteRecord(imagePath string) error {
	err := os.Remove(w.AnnotationPath(ImageID(imagePath)))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// ListRecordIDs returns the annotation ids present on disk.
func (w *Workspace) ListRecordIDs() ([]string, error) {
	entries, err := os.ReadDir(w.Dir(AnnotationsDir))
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if name := e.Name(); strings.HasSuffix(name, ".json") {
			ids = append(ids, strings.TrimSuffix(name, ".json"))
		}
	}
	return ids, nil
}
