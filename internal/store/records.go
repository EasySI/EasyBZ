package store

import (
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/EasySI/EasyBZ/internal/domain"
)

// ImageID derives a stable annotation file name from an image path using
// SHA-256. legacyImageID returns the older SHA-1 based name so existing
// workspaces can still be read and migrated.
func ImageID(imagePath string) string {
	sum := sha256.Sum256([]byte(imagePath))
	return hex.EncodeToString(sum[:])
}

func legacyImageID(imagePath string) string {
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

// LoadRecord reads annotations/<ImageID(path)>.json, falling back to the
// legacy SHA-1 name for workspaces created before the id scheme changed. It
// returns os.ErrNotExist when the image has never been annotated.
func (w *Workspace) LoadRecord(imagePath string) (*domain.ImageRecord, error) {
	rec, err := w.LoadRecordByID(ImageID(imagePath))
	if err == nil || !errors.Is(err, os.ErrNotExist) {
		return rec, err
	}
	return w.LoadRecordByID(legacyImageID(imagePath))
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
// record is sanitised first so invalid annotations are never persisted, and a
// stale legacy file for the same image is removed once the new one is written.
func (w *Workspace) SaveRecord(rec *domain.ImageRecord) error {
	if err := sanitizeRecord(rec); err != nil {
		return err
	}
	if err := WriteJSONAtomic(w.AnnotationPath(ImageID(rec.Path)), rec); err != nil {
		return err
	}
	if old := legacyImageID(rec.Path); old != ImageID(rec.Path) {
		_ = os.Remove(w.AnnotationPath(old))
	}
	return nil
}

// MigrateAnnotationIDs renames annotation files named with the legacy SHA-1 id
// to the current SHA-256 id. It is idempotent, ignores undecodable files, and
// drops a stale legacy copy when the destination already exists.
func (w *Workspace) MigrateAnnotationIDs() error {
	entries, err := os.ReadDir(w.Dir(AnnotationsDir))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	changed := false
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		oldID := strings.TrimSuffix(e.Name(), ".json")
		data, err := os.ReadFile(w.AnnotationPath(oldID))
		if err != nil {
			continue
		}
		var rec domain.ImageRecord
		if json.Unmarshal(data, &rec) != nil || rec.Path == "" {
			continue
		}
		newID := ImageID(rec.Path)
		if newID == oldID {
			continue
		}
		dst := w.AnnotationPath(newID)
		if _, err := os.Stat(dst); err == nil {
			// Already migrated; discard the stale legacy file.
			if os.Remove(w.AnnotationPath(oldID)) == nil {
				changed = true
			}
			continue
		}
		if err := os.Rename(w.AnnotationPath(oldID), dst); err != nil {
			continue
		}
		changed = true
	}
	if changed {
		_ = syncDir(w.Dir(AnnotationsDir))
	}
	return nil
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

// DeleteRecord removes the annotation file for imagePath, if present, along
// with any legacy-named copy.
func (w *Workspace) DeleteRecord(imagePath string) error {
	var firstErr error
	for _, id := range []string{ImageID(imagePath), legacyImageID(imagePath)} {
		if err := os.Remove(w.AnnotationPath(id)); err != nil && !errors.Is(err, os.ErrNotExist) && firstErr == nil {
			firstErr = err
		}
		if firstErr != nil {
			break
		}
	}
	return firstErr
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
