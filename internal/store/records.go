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
	if !validRecordID(id) {
		return nil, fmt.Errorf("%w: bad id %q", ErrInvalidRecord, id)
	}
	data, err := os.ReadFile(w.AnnotationPath(id))
	if err != nil {
		return nil, err
	}
	var rec domain.ImageRecord
	if err := json.Unmarshal(data, &rec); err != nil {
		return nil, fmt.Errorf("decode record %s: %w", id, err)
	}
	if err := sanitizeRecord(&rec); err != nil {
		return nil, fmt.Errorf("record %s: %w", id, err)
	}
	return &rec, nil
}

// SaveRecord writes the record to its annotation JSON file atomically. The
// record is sanitised first so invalid annotations are never persisted.
func (w *Workspace) SaveRecord(rec *domain.ImageRecord) error {
	if err := sanitizeRecord(rec); err != nil {
		return err
	}
	return WriteJSONAtomic(w.AnnotationPath(ImageID(rec.Path)), rec)
}

// ErrInvalidRecord reports a record whose header data cannot be used.
var ErrInvalidRecord = errors.New("invalid image record")

var validStatuses = map[domain.ImageStatus]bool{
	domain.StatusUnlabeled:  true,
	domain.StatusInProgress: true,
	domain.StatusDone:       true,
	domain.StatusSkipped:    true,
}

// validRecordID reports whether id is safe to join into an annotation path.
func validRecordID(id string) bool {
	return id != "" && id != "." && id != ".." && !strings.ContainsAny(id, "/\\")
}

// sanitizeRecord validates rec in place. It normalises benign legacy omissions
// (missing schema version or status), renumbers empty/duplicate annotation ids,
// and drops annotations that fail domain.Annotation.Valid so one malformed
// shape cannot discard the rest of the image. Header-level corruption returns
// an error.
func sanitizeRecord(rec *domain.ImageRecord) error {
	if rec == nil {
		return ErrInvalidRecord
	}
	if strings.TrimSpace(rec.Path) == "" {
		return fmt.Errorf("%w: empty image path", ErrInvalidRecord)
	}
	if rec.Width < 0 || rec.Height < 0 {
		return fmt.Errorf("%w: negative dimensions %dx%d", ErrInvalidRecord, rec.Width, rec.Height)
	}
	switch {
	case rec.SchemaVersion == 0:
		rec.SchemaVersion = domain.SchemaVersion
	case rec.SchemaVersion > domain.SchemaVersion:
		return fmt.Errorf("%w: record schema %d > %d", ErrUnsupportedSchema, rec.SchemaVersion, domain.SchemaVersion)
	}
	if rec.Status == "" {
		rec.Status = domain.StatusUnlabeled
	} else if !validStatuses[rec.Status] {
		return fmt.Errorf("%w: unknown status %q", ErrInvalidRecord, rec.Status)
	}

	// Reserve every id already present so generated ids never collide.
	used := make(map[string]bool, len(rec.Annotations))
	for _, a := range rec.Annotations {
		if a.ID != "" {
			used[a.ID] = true
		}
	}
	seq := 0
	nextID := func() string {
		for {
			seq++
			id := fmt.Sprintf("a%d", seq)
			if !used[id] {
				used[id] = true
				return id
			}
		}
	}

	out := make([]domain.Annotation, 0, len(rec.Annotations))
	for _, a := range rec.Annotations {
		if a.ID == "" {
			a.ID = nextID()
		}
		if !a.Valid() {
			continue
		}
		out = append(out, a)
	}
	// Duplicate ids would make selection and deletion ambiguous; renumber later
	// occurrences now that invalid shapes no longer compete for ids.
	seen := make(map[string]bool, len(out))
	for i := range out {
		if seen[out[i].ID] {
			out[i].ID = nextID()
		}
		seen[out[i].ID] = true
	}
	if out == nil {
		out = []domain.Annotation{}
	}
	rec.Annotations = out
	return nil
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
