// Package session holds the live editing state for one open workspace: the
// project manifest, the list of image records, and operations that persist
// changes to disk. The UI renders from a Session instead of static mock data.
package session

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/EasySI/EasyBZ/internal/domain"
	"github.com/EasySI/EasyBZ/internal/media"
	"github.com/EasySI/EasyBZ/internal/store"
)

// Session is one open project.
type Session struct {
	WS      *store.Workspace
	Project *domain.Project
	Records []*domain.ImageRecord
	Index   int
}

// Open loads an existing workspace from root.
func Open(root string) (*Session, error) {
	ws, err := store.NewWorkspace(root)
	if err != nil {
		return nil, err
	}
	proj, err := ws.Load()
	if err != nil {
		return nil, err
	}
	// Rename any annotations still keyed by the legacy SHA-1 id before the
	// record list is rebuilt.
	if err := ws.MigrateAnnotationIDs(); err != nil {
		return nil, err
	}
	s := &Session{WS: ws, Project: proj}
	if err := s.reload(); err != nil {
		return nil, err
	}
	return s, nil
}

// Create initialises a new workspace at root and imports images from srcDir.
// When copyImages is true the files are copied into the workspace, otherwise
// they are referenced in place.
func Create(root, name string, srcDir string, copyImages bool) (*Session, error) {
	ws, err := store.NewWorkspace(root)
	if err != nil {
		return nil, err
	}
	mode := domain.ImageModeReference
	imageRoot := srcDir
	if copyImages {
		mode = domain.ImageModeCopy
		imageRoot = "images"
	}
	proj := domain.NewProject(name, imageRoot, mode)
	if err := ws.Init(proj); err != nil {
		return nil, err
	}
	s := &Session{WS: ws, Project: proj}
	if srcDir != "" {
		if err := s.ImportFolder(srcDir); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// Title returns the project display name.
func (s *Session) Title() string {
	if s.Project != nil && s.Project.Name != "" {
		return s.Project.Name
	}
	return filepath.Base(s.WS.Root)
}

// Current returns the active image record, or nil when empty.
func (s *Session) Current() *domain.ImageRecord {
	if s.Index >= 0 && s.Index < len(s.Records) {
		return s.Records[s.Index]
	}
	return nil
}

// CurrentImagePath returns the absolute path of the active image.
func (s *Session) CurrentImagePath() string {
	if rec := s.Current(); rec != nil {
		return s.WS.ResolveImage(rec)
	}
	return ""
}

// imageSourceDir is where the source images live on disk.
func (s *Session) imageSourceDir() string {
	if s.Project.ImageMode == domain.ImageModeCopy {
		return s.WS.Dir(store.ImagesDir)
	}
	if s.Project.ImageRoot != "" {
		if filepath.IsAbs(s.Project.ImageRoot) {
			return s.Project.ImageRoot
		}
		return filepath.Join(s.WS.Root, s.Project.ImageRoot)
	}
	return s.WS.Dir(store.ImagesDir)
}

// reload rebuilds the record list from the images on disk, merging any saved
// annotation documents.
func (s *Session) reload() error {
	dir := s.imageSourceDir()
	var paths []string
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if media.IsSupported(path) {
			paths = append(paths, path)
		}
		return nil
	})
	sort.Strings(paths)

	s.Records = s.Records[:0]
	seen := make(map[string]bool, len(paths))
	for _, abs := range paths {
		rel := s.recordPath(abs)
		rec, err := s.WS.LoadRecord(rel)
		if err != nil || rec == nil {
			w, h, _ := media.Config(abs)
			rec = domain.NewImageRecord(rel, w, h)
		}
		if rec.Derived {
			// App-generated outputs (crop / baked) are exports, not images.
			seen[rel] = true
			continue
		}
		s.Records = append(s.Records, rec)
		seen[rel] = true
	}
	// Include records that reference images stored outside the scanned image
	// root (e.g. datasets merged in reference mode).
	if ids, err := s.WS.ListRecordIDs(); err == nil {
		for _, id := range ids {
			rec, err := s.WS.LoadRecordByID(id)
			if err != nil || rec == nil || rec.Path == "" || rec.Derived || seen[rec.Path] {
				continue
			}
			if _, err := os.Stat(s.WS.ResolveImage(rec)); err != nil {
				continue
			}
			s.Records = append(s.Records, rec)
			seen[rec.Path] = true
		}
	}
	if s.Index < 0 {
		s.Index = 0
	}
	if s.Index >= len(s.Records) {
		s.Index = len(s.Records) - 1
	}
	if s.Index < 0 {
		s.Index = 0
	}
	return nil
}

// recordPath converts an absolute image path into the form stored in a record:
// workspace-relative for copy mode, absolute for reference mode.
func (s *Session) recordPath(abs string) string {
	if s.Project.ImageMode == domain.ImageModeCopy {
		if rel, err := filepath.Rel(s.WS.Root, abs); err == nil {
			return filepath.ToSlash(rel)
		}
	}
	return abs
}

// ImportFolder scans dir recursively and adds every supported image.
func (s *Session) ImportFolder(dir string) error {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	var files []string
	err = filepath.WalkDir(abs, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if media.IsSupported(path) {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return err
	}
	return s.ImportFiles(files)
}

// ImportFiles adds the given image files to the project.
func (s *Session) ImportFiles(files []string) error {
	existing := make(map[string]bool, len(s.Records))
	for _, r := range s.Records {
		existing[r.Path] = true
	}
	for _, src := range files {
		abs, err := filepath.Abs(src)
		if err != nil {
			continue
		}
		var target string
		if s.Project.ImageMode == domain.ImageModeCopy {
			name := filepath.Base(abs)
			dst := filepath.Join(s.WS.Dir(store.ImagesDir), name)
			dst = uniquePath(dst)
			if err := copyFile(abs, dst); err != nil {
				continue
			}
			target = dst
		} else {
			target = abs
		}
		rel := s.recordPath(target)
		if existing[rel] {
			continue
		}
		w, h, _ := media.Config(target)
		rec := domain.NewImageRecord(rel, w, h)
		if err := s.WS.SaveRecord(rec); err != nil {
			continue
		}
		s.Records = append(s.Records, rec)
		existing[rel] = true
	}
	return nil
}

// MergeRecords folds externally imported records into the project. Each input
// record must carry an absolute image path and absolute-pixel annotations; the
// path is rewritten to the workspace's stored form (relative for copy mode) and
// the record is persisted. Records whose image is already present are skipped.
// It returns the number of newly added records.
func (s *Session) MergeRecords(records []domain.ImageRecord) (int, error) {
	existing := make(map[string]bool, len(s.Records))
	for _, r := range s.Records {
		existing[r.Path] = true
	}
	added := 0
	for i := range records {
		rec := records[i]
		abs := rec.Path
		if abs == "" {
			continue
		}
		if !filepath.IsAbs(abs) {
			if a, err := filepath.Abs(abs); err == nil {
				abs = a
			}
		}
		var target string
		if s.Project.ImageMode == domain.ImageModeCopy {
			name := filepath.Base(abs)
			dst := filepath.Join(s.WS.Dir(store.ImagesDir), name)
			dst = uniquePath(dst)
			if err := copyFile(abs, dst); err != nil {
				continue
			}
			target = dst
		} else {
			target = abs
		}
		rel := s.recordPath(target)
		if existing[rel] {
			continue
		}
		rec.Path = rel
		if rec.SchemaVersion == 0 {
			rec.SchemaVersion = domain.SchemaVersion
		}
		if rec.Width <= 0 || rec.Height <= 0 {
			w, h, _ := media.Config(target)
			rec.Width, rec.Height = w, h
		}
		now := time.Now().UTC()
		if rec.CreatedAt.IsZero() {
			rec.CreatedAt = now
		}
		rec.UpdatedAt = now
		if err := s.WS.SaveRecord(&rec); err != nil {
			continue
		}
		s.Records = append(s.Records, &rec)
		existing[rel] = true
		added++
	}
	return added, nil
}

func uniquePath(dst string) string {
	if _, err := os.Stat(dst); errors.Is(err, os.ErrNotExist) {
		return dst
	}
	ext := filepath.Ext(dst)
	base := strings.TrimSuffix(dst, ext)
	for i := 1; ; i++ {
		cand := fmt.Sprintf("%s-%d%s", base, i, ext)
		if _, err := os.Stat(cand); errors.Is(err, os.ErrNotExist) {
			return cand
		}
	}
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// SaveCurrent persists the active record's annotations.
func (s *Session) SaveCurrent() error {
	rec := s.Current()
	if rec == nil {
		return nil
	}
	rec.UpdatedAt = time.Now().UTC()
	return s.WS.SaveRecord(rec)
}

// SaveProject persists the project manifest.
func (s *Session) SaveProject() error {
	s.Project.UpdatedAt = time.Now().UTC()
	return s.WS.Save(s.Project)
}

// SetStatus updates the active record's status and saves.
func (s *Session) SetStatus(status domain.ImageStatus) error {
	rec := s.Current()
	if rec == nil {
		return nil
	}
	rec.Status = status
	return s.SaveCurrent()
}

// AddAnnotation appends an annotation to the active record and saves.
func (s *Session) AddAnnotation(a domain.Annotation) error {
	rec := s.Current()
	if rec == nil {
		return errors.New("no current image")
	}
	if a.ID == "" {
		a.ID = nextID(rec)
	}
	rec.Annotations = append(rec.Annotations, a)
	if rec.Status == domain.StatusUnlabeled {
		rec.Status = domain.StatusInProgress
	}
	return s.SaveCurrent()
}

// DeleteAnnotation removes the annotation with id from the active record.
func (s *Session) DeleteAnnotation(id string) error {
	rec := s.Current()
	if rec == nil {
		return nil
	}
	out := rec.Annotations[:0]
	for _, a := range rec.Annotations {
		if a.ID != id {
			out = append(out, a)
		}
	}
	rec.Annotations = out
	return s.SaveCurrent()
}

// ReplaceAnnotation swaps the annotation with the same id.
func (s *Session) ReplaceAnnotation(a domain.Annotation) error {
	rec := s.Current()
	if rec == nil {
		return nil
	}
	for i := range rec.Annotations {
		if rec.Annotations[i].ID == a.ID {
			rec.Annotations[i] = a
			return s.SaveCurrent()
		}
	}
	return s.AddAnnotation(a)
}

func nextID(rec *domain.ImageRecord) string {
	max := 0
	for _, a := range rec.Annotations {
		var n int
		if _, err := fmt.Sscanf(a.ID, "a%d", &n); err == nil && n > max {
			max = n
		}
	}
	return fmt.Sprintf("a%d", max+1)
}
