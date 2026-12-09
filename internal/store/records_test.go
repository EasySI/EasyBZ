package store

import (
	"errors"
	"os"
	"testing"

	"github.com/EasySI/EasyBZ/internal/domain"
)

func rectAnn(id string) domain.Annotation {
	return domain.NewAnnotation(id, domain.ShapeRectangle, "car",
		[]domain.Point{{X: 1, Y: 2}, {X: 5, Y: 6}})
}

// TestRecordRoundTripSanitizes verifies SaveRecord drops invalid annotations,
// fills in empty ids and reloads a clean record.
func TestRecordRoundTripSanitizes(t *testing.T) {
	ws, err := NewWorkspace(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	rec := domain.NewImageRecord("images/a.png", 64, 48)
	rec.Status = domain.StatusDone
	badPoly := domain.NewAnnotation("a2", domain.ShapePolygon, "car",
		[]domain.Point{{X: 0, Y: 0}, {X: 1, Y: 1}}) // too few points
	unknown := domain.NewAnnotation("a3", domain.ShapeType("blob"), "car", nil)
	noID := domain.NewAnnotation("", domain.ShapePolygon, "person",
		[]domain.Point{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 1, Y: 1}})
	rec.Annotations = []domain.Annotation{rectAnn("a1"), badPoly, unknown, noID}

	if err := ws.SaveRecord(rec); err != nil {
		t.Fatalf("save: %v", err)
	}
	if len(rec.Annotations) != 2 {
		t.Fatalf("in-place annotations = %d, want 2", len(rec.Annotations))
	}

	got, err := ws.LoadRecord("images/a.png")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if got.SchemaVersion != domain.SchemaVersion {
		t.Errorf("schema = %d, want %d", got.SchemaVersion, domain.SchemaVersion)
	}
	if got.Status != domain.StatusDone {
		t.Errorf("status = %q, want done", got.Status)
	}
	if len(got.Annotations) != 2 {
		t.Fatalf("annotations = %d, want 2", len(got.Annotations))
	}
	if got.Annotations[0].ID != "a1" {
		t.Errorf("first id = %q, want a1", got.Annotations[0].ID)
	}
	if id := got.Annotations[1].ID; id == "" || id == "a1" {
		t.Errorf("generated id = %q, want unique non-empty", id)
	}
}

func TestRecordHeaderValidation(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*domain.ImageRecord)
		want   error
	}{
		{"empty path", func(r *domain.ImageRecord) { r.Path = "" }, ErrInvalidRecord},
		{"negative dims", func(r *domain.ImageRecord) { r.Width = -1 }, ErrInvalidRecord},
		{"unknown status", func(r *domain.ImageRecord) { r.Status = "watched" }, ErrInvalidRecord},
		{"future schema", func(r *domain.ImageRecord) { r.SchemaVersion = domain.SchemaVersion + 1 }, ErrUnsupportedSchema},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := domain.NewImageRecord("images/a.png", 10, 10)
			tc.mutate(rec)
			if err := sanitizeRecord(rec); !errors.Is(err, tc.want) {
				t.Errorf("err = %v, want %v", err, tc.want)
			}
		})
	}

	// Legacy records with no schema version or status are normalised.
	rec := &domain.ImageRecord{Path: "x.png"}
	if err := sanitizeRecord(rec); err != nil {
		t.Fatalf("legacy record: %v", err)
	}
	if rec.SchemaVersion != domain.SchemaVersion {
		t.Errorf("schema = %d, want %d", rec.SchemaVersion, domain.SchemaVersion)
	}
	if rec.Status != domain.StatusUnlabeled {
		t.Errorf("status = %q, want unlabeled", rec.Status)
	}
}

func TestDuplicateAnnotationIDsRenumbered(t *testing.T) {
	rec := domain.NewImageRecord("x.png", 10, 10)
	rec.Annotations = []domain.Annotation{rectAnn("a1"), rectAnn("a1")}
	if err := sanitizeRecord(rec); err != nil {
		t.Fatalf("sanitize: %v", err)
	}
	if len(rec.Annotations) != 2 || rec.Annotations[0].ID == rec.Annotations[1].ID {
		t.Errorf("ids not renumbered: %+v", rec.Annotations)
	}
}

func TestRecordIDPathEscape(t *testing.T) {
	ws, err := NewWorkspace(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"", "..", "../evil", "a/b", `a\b`} {
		if _, err := ws.LoadRecordByID(id); !errors.Is(err, ErrInvalidRecord) {
			t.Errorf("LoadRecordByID(%q) err = %v, want ErrInvalidRecord", id, err)
		}
	}
}

// TestImageIDUsesSHA256 checks the new id is full-length SHA-256 hex and that
// the legacy SHA-1 id is retained under a different name.
func TestImageIDUsesSHA256(t *testing.T) {
	const path = "images/a.png"
	id := ImageID(path)
	if len(id) != 64 {
		t.Errorf("ImageID length = %d, want 64", len(id))
	}
	if id == legacyImageID(path) {
		t.Error("SHA-256 id must differ from legacy SHA-1 id")
	}
}

// TestLegacyRecordFallbackAndMigration verifies old SHA-1 named records load
// and move to the SHA-256 name when saved.
func TestLegacyRecordFallbackAndMigration(t *testing.T) {
	ws, err := NewWorkspace(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	rec := domain.NewImageRecord("images/a.png", 64, 48)
	rec.Annotations = []domain.Annotation{rectAnn("a1")}
	legacy := legacyImageID(rec.Path)
	if err := WriteJSONAtomic(ws.AnnotationPath(legacy), rec); err != nil {
		t.Fatal(err)
	}

	got, err := ws.LoadRecord("images/a.png")
	if err != nil {
		t.Fatalf("legacy load: %v", err)
	}
	if len(got.Annotations) != 1 {
		t.Fatalf("annotations = %d, want 1", len(got.Annotations))
	}

	if err := ws.SaveRecord(rec); err != nil {
		t.Fatalf("save: %v", err)
	}
	if _, err := os.Stat(ws.AnnotationPath(legacy)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("legacy file still present after save")
	}
	if _, err := os.Stat(ws.AnnotationPath(ImageID(rec.Path))); err != nil {
		t.Errorf("new id file missing: %v", err)
	}
}

// TestMigrateAnnotationIDs verifies the eager rename used on workspace open.
func TestMigrateAnnotationIDs(t *testing.T) {
	ws, err := NewWorkspace(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	rec := domain.NewImageRecord("images/b.png", 10, 10)
	legacy := legacyImageID(rec.Path)
	if err := WriteJSONAtomic(ws.AnnotationPath(legacy), rec); err != nil {
		t.Fatal(err)
	}
	if err := ws.MigrateAnnotationIDs(); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if _, err := os.Stat(ws.AnnotationPath(legacy)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("legacy file still present after migration")
	}
	if _, err := os.Stat(ws.AnnotationPath(ImageID(rec.Path))); err != nil {
		t.Errorf("migrated file missing: %v", err)
	}
	// Idempotent: a second pass is a no-op.
	if err := ws.MigrateAnnotationIDs(); err != nil {
		t.Errorf("second migrate: %v", err)
	}
}

func TestDeleteRecordRemovesBothIDs(t *testing.T) {
	ws, err := NewWorkspace(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	const path = "images/c.png"
	rec := domain.NewImageRecord(path, 10, 10)
	for _, id := range []string{ImageID(path), legacyImageID(path)} {
		if err := WriteJSONAtomic(ws.AnnotationPath(id), rec); err != nil {
			t.Fatal(err)
		}
	}
	if err := ws.DeleteRecord(path); err != nil {
		t.Fatalf("delete: %v", err)
	}
	for _, id := range []string{ImageID(path), legacyImageID(path)} {
		if _, err := os.Stat(ws.AnnotationPath(id)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s still present", id)
		}
	}
}

func TestSaveRecordRejectsNil(t *testing.T) {
	ws, err := NewWorkspace(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := ws.SaveRecord(nil); !errors.Is(err, ErrInvalidRecord) {
		t.Errorf("SaveRecord(nil) err = %v, want ErrInvalidRecord", err)
	}
}
