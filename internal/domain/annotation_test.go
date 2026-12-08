package domain

import (
	"encoding/json"
	"testing"
)

func TestAnnotationJSONRoundTrip(t *testing.T) {
	original := NewAnnotation("a1", ShapePolygon, "road", []Point{{1, 2}, {3, 4}, {5, 6}})
	original.Closed = true
	original.Attributes = map[string]any{"occluded": false}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var got Annotation
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if got.Type != original.Type || got.Label != original.Label {
		t.Fatalf("type/label mismatch: %+v", got)
	}
	if len(got.Points) != 3 || got.Points[1] != (Point{3, 4}) {
		t.Fatalf("points mismatch: %+v", got.Points)
	}
	if !got.Closed || !got.Visible {
		t.Fatalf("flags not preserved: %+v", got)
	}
}

func TestAnnotationBounds(t *testing.T) {
	a := NewAnnotation("a1", ShapeRectangle, "person", []Point{{10, 20}, {4, 5}})

	r := a.Bounds()
	if r.MinX != 4 || r.MinY != 5 || r.MaxX != 10 || r.MaxY != 20 {
		t.Fatalf("unexpected bounds: %+v", r)
	}
	if got := r.Area(); got != 90 {
		t.Fatalf("area = %v, want 90", got)
	}
}
