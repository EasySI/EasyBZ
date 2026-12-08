package formats

import (
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/EasySI/EasyBZ/internal/domain"
)

// makeImage writes a small valid PNG and returns its path.
func makeImage(t *testing.T, dir, name string) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 64, 48))
	for y := 0; y < 48; y++ {
		for x := 0; x < 64; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x * 4), G: uint8(y * 5), B: 128, A: 255})
		}
	}
	path := filepath.Join(dir, name)
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func sampleRecord(path string) domain.ImageRecord {
	rec := domain.NewImageRecord(path, 64, 48)
	rec.Status = domain.StatusDone
	rec.Annotations = []domain.Annotation{
		domain.NewAnnotation("a1", domain.ShapeRectangle, "car",
			[]domain.Point{{X: 4, Y: 6}, {X: 30, Y: 34}}),
		domain.NewAnnotation("a2", domain.ShapePolygon, "person",
			[]domain.Point{{X: 10, Y: 10}, {X: 40, Y: 12}, {X: 25, Y: 40}}),
	}
	return *rec
}

func TestRoundTrip(t *testing.T) {
	cases := []struct {
		format Format
		want   int // minimum annotations recovered
	}{
		{FormatLabelMe, 2},
		{FormatCOCO, 2},
		{FormatYOLO, 2}, // both shapes become bounding boxes
		{FormatVOC, 2},
	}
	for _, tc := range cases {
		t.Run(string(tc.format), func(t *testing.T) {
			srcDir := t.TempDir()
			imgPath := makeImage(t, srcDir, "frame.png")
			rec := sampleRecord(imgPath)
			proj := domain.NewProject("test", srcDir, domain.ImageModeReference)
			proj.Labels = []domain.Label{{Name: "car"}, {Name: "person"}}

			outDir := t.TempDir()
			opts := ExportOptions{CopyImages: true, OnlyDone: false}
			if err := Export(context.Background(), tc.format, outDir, proj,
				[]domain.ImageRecord{rec}, opts); err != nil {
				t.Fatalf("export: %v", err)
			}

			recs, err := Import(context.Background(), tc.format, outDir, ImportOptions{})
			if err != nil {
				t.Fatalf("import: %v", err)
			}
			if len(recs) != 1 {
				t.Fatalf("imported %d records, want 1", len(recs))
			}
			got := len(recs[0].Annotations)
			if got < tc.want {
				t.Fatalf("imported %d annotations, want >= %d", got, tc.want)
			}
		})
	}
}

func TestImportEmptyDir(t *testing.T) {
	dir := t.TempDir()
	if _, err := Import(context.Background(), FormatLabelMe, dir, ImportOptions{}); err != nil {
		t.Fatalf("labelme import of empty dir: %v", err)
	}
	if _, err := Import(context.Background(), FormatYOLO, dir, ImportOptions{}); err == nil {
		t.Fatal("yolo import of empty dir should error (no classes)")
	}
}
