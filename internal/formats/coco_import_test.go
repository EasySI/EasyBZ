package formats

import (
	"encoding/json"
	"encoding/xml"
	"os"
	"path/filepath"
	"testing"

	"github.com/EasySI/EasyBZ/internal/domain"
)

func writeJSON(t *testing.T, path string, v any) {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestCOCOImportRobustness covers flat/nested segmentation, duplicate image
// ids, unknown categories, missing dimensions and invalid bboxes.
func TestCOCOImportRobustness(t *testing.T) {
	dir := t.TempDir()
	makeImage(t, dir, "a.png")
	doc := map[string]any{
		"images": []any{
			map[string]any{"id": 1, "file_name": "a.png", "width": 0, "height": 0},
			// duplicate id: keep the first, ignore this one
			map[string]any{"id": 1, "file_name": "a.png", "width": 64, "height": 48},
		},
		"categories": []any{map[string]any{"id": 1, "name": "car"}},
		"annotations": []any{
			// flat segmentation [x,y,...]
			map[string]any{"id": 1, "image_id": 1, "category_id": 1,
				"bbox": []any{1, 2, 10, 10}, "segmentation": []any{3, 4, 13, 4, 13, 14}},
			// nested segmentation [[x,y,...]]
			map[string]any{"id": 2, "image_id": 1, "category_id": 1,
				"bbox": []any{1, 2, 10, 10}, "segmentation": []any{[]any{5, 5, 15, 5, 15, 15}}},
			// unknown category is skipped
			map[string]any{"id": 3, "image_id": 1, "category_id": 99, "bbox": []any{1, 2, 3, 4}},
			// zero-width bbox is skipped
			map[string]any{"id": 4, "image_id": 1, "category_id": 1, "bbox": []any{1, 2, 0, 4}},
		},
	}
	writeJSON(t, filepath.Join(dir, "annotations.json"), doc)

	recs, err := importCOCO(dir)
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if len(recs) != 1 {
		t.Fatalf("records = %d, want 1 (duplicate id deduped)", len(recs))
	}
	r := recs[0]
	// The kept image entry had zero dimensions; they must be derived from disk.
	if r.Width != 64 || r.Height != 48 {
		t.Errorf("dims = %dx%d, want 64x48", r.Width, r.Height)
	}
	if len(r.Annotations) != 2 {
		t.Fatalf("annotations = %d, want 2 (flat + nested polygon)", len(r.Annotations))
	}
	for _, a := range r.Annotations {
		if a.Type != domain.ShapePolygon || len(a.Points) != 3 {
			t.Errorf("annotation = %v with %d points, want polygon with 3", a.Type, len(a.Points))
		}
	}
}

func TestDatasetImagePath(t *testing.T) {
	root := t.TempDir()
	inAbs := filepath.Join(root, "x.png")
	outside := filepath.Join(t.TempDir(), "y.png")
	cases := []struct {
		name, base, in string
		ok             bool
	}{
		{"relative", root, "x.png", true},
		{"absolute inside", root, inAbs, true},
		{"parent escape", root, "../y.png", false},
		{"absolute outside", root, outside, false},
		{"windows escape", root, `..\..\z.png`, false},
		{"empty", root, "  ", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, ok := datasetImagePath(root, tc.base, tc.in); ok != tc.ok {
				t.Errorf("datasetImagePath(%q) ok = %v, want %v", tc.in, ok, tc.ok)
			}
		})
	}
}

// TestImportPathEscape verifies every importer rejects image references that
// point outside the dataset directory.
func TestImportPathEscape(t *testing.T) {
	t.Run("coco", func(t *testing.T) {
		root := t.TempDir()
		makeImage(t, root, "ok.png")
		outside := makeImage(t, t.TempDir(), "secret.png")
		rel, err := filepath.Rel(root, outside)
		if err != nil {
			t.Fatal(err)
		}
		doc := map[string]any{
			"images": []any{
				map[string]any{"id": 1, "file_name": "ok.png", "width": 64, "height": 48},
				map[string]any{"id": 2, "file_name": rel},
				map[string]any{"id": 3, "file_name": outside},
			},
			"categories": []any{map[string]any{"id": 1, "name": "car"}},
			"annotations": []any{
				map[string]any{"image_id": 1, "category_id": 1, "bbox": []any{1, 2, 10, 10}},
				map[string]any{"image_id": 2, "category_id": 1, "bbox": []any{1, 2, 10, 10}},
				map[string]any{"image_id": 3, "category_id": 1, "bbox": []any{1, 2, 10, 10}},
			},
		}
		writeJSON(t, filepath.Join(root, "annotations.json"), doc)
		recs, err := importCOCO(root)
		if err != nil {
			t.Fatalf("import: %v", err)
		}
		if len(recs) != 1 || recs[0].Path != filepath.Join(root, "ok.png") {
			t.Fatalf("records = %v, want only ok.png", recs)
		}
	})

	t.Run("labelme", func(t *testing.T) {
		root := t.TempDir()
		outside := makeImage(t, t.TempDir(), "secret.png")
		rel, err := filepath.Rel(root, outside)
		if err != nil {
			t.Fatal(err)
		}
		writeJSON(t, filepath.Join(root, "bad.json"), labelMeFile{
			ImagePath: rel,
			Shapes:    []labelMeShape{{Label: "car", ShapeType: "rectangle", Points: [][]float64{{1, 2}, {5, 6}}}},
		})
		recs, err := importLabelMe(root)
		if err != nil {
			t.Fatalf("import: %v", err)
		}
		if len(recs) != 0 {
			t.Fatalf("records = %d, want 0 (escaping image rejected)", len(recs))
		}
	})

	t.Run("voc", func(t *testing.T) {
		root := t.TempDir()
		outside := makeImage(t, t.TempDir(), "secret.png")
		rel, err := filepath.Rel(root, outside)
		if err != nil {
			t.Fatal(err)
		}
		data, err := xml.Marshal(vocDoc{Filename: rel, Width: 64, Height: 48,
			Objects: []vocObject{{Name: "car", Box: vocBox{XMin: 1, YMin: 2, XMax: 5, YMax: 6}}}})
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "bad.xml"), data, 0o644); err != nil {
			t.Fatal(err)
		}
		recs, err := importVOC(root)
		if err != nil {
			t.Fatalf("import: %v", err)
		}
		if len(recs) != 0 {
			t.Fatalf("records = %d, want 0 (escaping image rejected)", len(recs))
		}
	})
}
