// Package session holds the live editing state for one open workspace: the
// project manifest, the list of image records, and operations that persist
// changes to disk. The UI renders from a Session instead of static mock data.
package session

import (
	"bytes"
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

	// stats caches the last Compute result. statsValid is cleared whenever the
	// records change, so the aggregate is rebuilt at most once per edit instead
	// of on every rendered frame.
	stats      Stats
	statsValid bool

	// rev increases on every mutation. UI views that cache derived lists (the
	// filtered image indices) compare it to know when to rebuild.
	rev uint64

	// idSeq caches the highest annotation number issued per record path so that
	// adding an annotation is O(1) after a one-time scan of the record's loaded
	// annotations. Numbers are never reused, which keeps undo/redo snapshots
	// (which restore whole annotation slices) free of id collisions.
	idSeq map[string]int
}

// Revision returns a counter that increases whenever records, annotations or
// statuses change.
func (s *Session) Revision() uint64 { return s.rev }

// invalidate drops derived caches after a mutation.
func (s *Session) invalidate() {
	s.statsValid = false
	s.rev++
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
		if _, err := s.ImportFolder(srcDir); err != nil {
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
	s.invalidate()
	dir := s.imageSourceDir()
	paths, _ := walkImages(dir)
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

// sameContent reports whether a and b are byte-identical regular files. It is
// used to avoid copying the same image into the workspace twice.
func sameContent(a, b string) bool {
	fa, err := os.Open(a)
	if err != nil {
		return false
	}
	defer fa.Close()
	fb, err := os.Open(b)
	if err != nil {
		return false
	}
	defer fb.Close()
	sa, err := fa.Stat()
	if err != nil {
		return false
	}
	sb, err := fb.Stat()
	if err != nil || sa.Size() != sb.Size() {
		return false
	}
	bufA := make([]byte, 64*1024)
	bufB := make([]byte, 64*1024)
	for {
		na, ea := io.ReadFull(fa, bufA)
		nb, eb := io.ReadFull(fb, bufB)
		if na != nb || !bytes.Equal(bufA[:na], bufB[:nb]) {
			return false
		}
		if ea != nil || eb != nil {
			return ea == eb && (ea == io.EOF || ea == io.ErrUnexpectedEOF)
		}
	}
}

// pathWithin reports whether path is dir itself or lies inside it.
func pathWithin(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	if err != nil {
		return false
	}
	if rel == "." {
		return true
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// ErrNoImages reports that a folder contained no supported image files.
var ErrNoImages = errors.New("没有找到支持的图片")

// walkImages collects every supported image under root, descending into
// directory symbolic links and Windows junctions. filepath.WalkDir only Lstats
// the root and refuses to enter a symlink, so a folder reached through a
// junction (OneDrive's "Known Folder Move" turns Pictures, Desktop and
// Documents into junctions) would yield zero images even though os.ReadDir can
// list it fine. Following links explicitly keeps those folders importable; the
// visited set stops link cycles from recursing forever.
func walkImages(root string) ([]string, error) {
	fi, err := os.Stat(root) // follows links, unlike Lstat
	if err != nil {
		return nil, err
	}
	if !fi.IsDir() {
		return nil, fmt.Errorf("%s 不是文件夹", root)
	}
	var files []string
	visited := make(map[string]bool)
	var walk func(dir string) error
	walk = func(dir string) error {
		real := dir
		if r, rerr := filepath.EvalSymlinks(dir); rerr == nil {
			real = r
		}
		if visited[real] {
			return nil
		}
		visited[real] = true
		entries, rerr := os.ReadDir(dir)
		if rerr != nil {
			return rerr
		}
		for _, e := range entries {
			p := filepath.Join(dir, e.Name())
			isDir := e.IsDir()
			if !isDir && e.Type()&os.ModeSymlink != 0 {
				if st, serr := os.Stat(p); serr == nil && st.IsDir() {
					isDir = true
				}
			}
			if isDir {
				// A subdirectory that cannot be read is skipped rather than
				// failing the whole import.
				_ = walk(p)
				continue
			}
			if media.IsSupported(p) {
				files = append(files, p)
			}
		}
		return nil
	}
	if err := walk(root); err != nil {
		return nil, err
	}
	return files, nil
}

// ImportFolder scans dir recursively and adds every supported image. It returns
// the number of images newly added.
func (s *Session) ImportFolder(dir string) (int, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return 0, err
	}
	files, err := walkImages(abs)
	if err != nil {
		return 0, err
	}
	if len(files) == 0 {
		return 0, ErrNoImages
	}
	return s.ImportFiles(files)
}

// ImportFiles adds the given image files to the project. It returns the number
// of records added; when every file failed it reports the first failure instead
// of silently succeeding with zero images.
func (s *Session) ImportFiles(files []string) (int, error) {
	s.invalidate()
	existing := make(map[string]bool, len(s.Records))
	for _, r := range s.Records {
		existing[r.Path] = true
	}
	imagesDir := s.WS.Dir(store.ImagesDir)
	added := 0
	var firstErr error
	fail := func(err error) {
		if firstErr == nil {
			firstErr = err
		}
	}
	for _, src := range files {
		abs, err := filepath.Abs(src)
		if err != nil {
			fail(err)
			continue
		}
		// In copy mode the images directory already holds imported images;
		// importing the workspace root must not copy them onto themselves
		// under a fresh name.
		if s.Project.ImageMode == domain.ImageModeCopy && pathWithin(imagesDir, abs) {
			continue
		}
		var target string
		if s.Project.ImageMode == domain.ImageModeCopy {
			name := filepath.Base(abs)
			dst := filepath.Join(imagesDir, name)
			if sameContent(abs, dst) {
				// The same image is already copied into the workspace; a
				// repeated import of the same folder must not duplicate it.
				continue
			}
			dst = uniquePath(dst)
			if err := copyFile(abs, dst); err != nil {
				fail(err)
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
			fail(err)
			continue
		}
		s.Records = append(s.Records, rec)
		existing[rel] = true
		added++
	}
	if added == 0 && firstErr != nil {
		return 0, firstErr
	}
	return added, nil
}

// MergeRecords folds externally imported records into the project. Each input
// record must carry an absolute image path and absolute-pixel annotations; the
// path is rewritten to the workspace's stored form (relative for copy mode) and
// the record is persisted. Records whose image is already present are skipped.
// It returns the number of newly added records.
func (s *Session) MergeRecords(records []domain.ImageRecord) (int, error) {
	s.invalidate()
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

// SaveCurrent persists the active record's annotations and invalidates the
// cached statistics, since callers mutate the record before saving.
func (s *Session) SaveCurrent() error {
	s.invalidate()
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
		a.ID = s.nextID(rec)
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

// nextID returns the next unused annotation id for rec. The first call for a
// record scans its annotations once to pick up ids loaded from disk; later calls
// increment the cached high-water mark instead of rescanning.
func (s *Session) nextID(rec *domain.ImageRecord) string {
	n, ok := s.idSeq[rec.Path]
	if !ok {
		for _, a := range rec.Annotations {
			var v int
			if _, err := fmt.Sscanf(a.ID, "a%d", &v); err == nil && v > n {
				n = v
			}
		}
	}
	n++
	if s.idSeq == nil {
		s.idSeq = make(map[string]int)
	}
	s.idSeq[rec.Path] = n
	return fmt.Sprintf("a%d", n)
}
