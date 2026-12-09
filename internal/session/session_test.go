package session

import (
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/EasySI/EasyBZ/internal/domain"
)

func writePNG(t *testing.T, path string) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 32, 24))
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	f.Close()
}

func TestCreateImportAnnotateReopen(t *testing.T) {
	tmp := t.TempDir()
	src := filepath.Join(tmp, "src")
	os.MkdirAll(src, 0o755)
	writePNG(t, filepath.Join(src, "a.png"))
	writePNG(t, filepath.Join(src, "b.png"))

	root := filepath.Join(tmp, "ws")
	s, err := Create(root, "测试项目", src, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Records) != 2 {
		t.Fatalf("want 2 records, got %d", len(s.Records))
	}
	if s.Current().Width != 32 || s.Current().Height != 24 {
		t.Fatalf("dims = %dx%d", s.Current().Width, s.Current().Height)
	}

	ann := domain.NewAnnotation("", domain.ShapeRectangle, "car",
		[]domain.Point{{X: 1, Y: 2}, {X: 10, Y: 20}})
	if err := s.AddAnnotation(ann); err != nil {
		t.Fatal(err)
	}
	if s.Current().Status != domain.StatusInProgress {
		t.Errorf("status = %s, want in_progress", s.Current().Status)
	}

	// Reopen and confirm the annotation persisted.
	s2, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(s2.Records) != 2 {
		t.Fatalf("reopen: want 2 records, got %d", len(s2.Records))
	}
	found := false
	for _, r := range s2.Records {
		for _, a := range r.Annotations {
			if a.Label == "car" {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("annotation did not persist across reopen")
	}

	st := s2.Compute()
	if st.Total != 2 || st.Annotations != 1 || st.InProgress != 1 {
		t.Fatalf("stats = %+v", st)
	}
}

func TestMergeRecords(t *testing.T) {
	tmp := t.TempDir()
	src := filepath.Join(tmp, "src")
	os.MkdirAll(src, 0o755)
	writePNG(t, filepath.Join(src, "a.png"))

	root := filepath.Join(tmp, "ws")
	s, err := Create(root, "merge", src, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Records) != 1 {
		t.Fatalf("want 1 record, got %d", len(s.Records))
	}

	ext := filepath.Join(tmp, "ext")
	os.MkdirAll(ext, 0o755)
	extImg := filepath.Join(ext, "b.png")
	writePNG(t, extImg)

	imported := domain.NewImageRecord(extImg, 32, 24)
	imported.Status = domain.StatusDone
	imported.Annotations = []domain.Annotation{
		domain.NewAnnotation("", domain.ShapeRectangle, "car",
			[]domain.Point{{X: 1, Y: 1}, {X: 8, Y: 8}}),
	}
	added, err := s.MergeRecords([]domain.ImageRecord{*imported})
	if err != nil {
		t.Fatal(err)
	}
	if added != 1 || len(s.Records) != 2 {
		t.Fatalf("added=%d records=%d", added, len(s.Records))
	}

	// Merging the same image again must be a no-op.
	added2, _ := s.MergeRecords([]domain.ImageRecord{*imported})
	if added2 != 0 {
		t.Fatalf("duplicate merge added %d", added2)
	}

	s2, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	st := s2.Compute()
	if st.Total != 2 || st.Done != 1 || st.Annotations != 1 {
		t.Fatalf("stats after reopen = %+v", st)
	}
}

// TestImportThroughDirLink guards Windows junction / symlinked folder roots
// (OneDrive's "Known Folder Move" makes Pictures a junction). filepath.WalkDir
// Lstats the root and would skip such a folder entirely, so the import walk
// must follow directory links.
func TestImportThroughDirLink(t *testing.T) {
	tmp := t.TempDir()
	real := filepath.Join(tmp, "real")
	os.MkdirAll(real, 0o755)
	writePNG(t, filepath.Join(real, "a.png"))

	link := filepath.Join(tmp, "link")
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	s, err := Create(filepath.Join(tmp, "ws"), "link", "", true)
	if err != nil {
		t.Fatal(err)
	}
	added, err := s.ImportFolder(link)
	if err != nil {
		t.Fatalf("import through dir link: %v", err)
	}
	if added != 1 || len(s.Records) != 1 {
		t.Fatalf("added=%d records=%d, want 1", added, len(s.Records))
	}
}

// TestImportNestedDirLink covers a junction encountered inside the tree, not
// just as the chosen root.
func TestImportNestedDirLink(t *testing.T) {
	tmp := t.TempDir()
	real := filepath.Join(tmp, "real")
	os.MkdirAll(real, 0o755)
	writePNG(t, filepath.Join(real, "a.png"))

	parent := filepath.Join(tmp, "parent")
	os.MkdirAll(parent, 0o755)
	if err := os.Symlink(real, filepath.Join(parent, "pics")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	s, err := Create(filepath.Join(tmp, "ws"), "nested", "", true)
	if err != nil {
		t.Fatal(err)
	}
	added, err := s.ImportFolder(parent)
	if err != nil {
		t.Fatalf("import nested dir link: %v", err)
	}
	if added != 1 || len(s.Records) != 1 {
		t.Fatalf("added=%d records=%d, want 1", added, len(s.Records))
	}
}

// TestImportEmptyFolder ensures a folder with nothing usable reports ErrNoImages
// instead of pretending the import succeeded.
func TestImportEmptyFolder(t *testing.T) {
	tmp := t.TempDir()
	empty := filepath.Join(tmp, "empty")
	os.MkdirAll(empty, 0o755)

	s, err := Create(filepath.Join(tmp, "ws"), "empty", "", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ImportFolder(empty); !errors.Is(err, ErrNoImages) {
		t.Fatalf("err = %v, want ErrNoImages", err)
	}
}
