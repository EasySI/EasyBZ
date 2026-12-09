package ui

import (
	"testing"

	"github.com/EasySI/EasyBZ/internal/domain"
)

func TestPointInPolygon(t *testing.T) {
	tri := []domain.Point{{X: 10, Y: 10}, {X: 40, Y: 10}, {X: 25, Y: 40}}
	if !pointInPolygon(tri, domain.Point{X: 25, Y: 20}) {
		t.Error("center point should be inside triangle")
	}
	// Inside the bounding box but outside the triangle.
	if pointInPolygon(tri, domain.Point{X: 35, Y: 35}) {
		t.Error("corner outside triangle should miss")
	}
	if pointInPolygon(tri[:2], domain.Point{X: 20, Y: 10}) {
		t.Error("degenerate polygon should never hit")
	}
}

func TestHitTestExact(t *testing.T) {
	u := &UI{}

	center := domain.Point{X: 50, Y: 50}
	size := domain.Size{W: 40, H: 10}
	rot := domain.NewAnnotation("rot", domain.ShapeRotatedRect, "car", nil)
	rot.Center = &center
	rot.Size = &size
	rot.Angle = 45

	rect := domain.NewAnnotation("rect", domain.ShapeRectangle, "car",
		[]domain.Point{{X: 0, Y: 0}, {X: 20, Y: 20}})

	tri := domain.NewAnnotation("tri", domain.ShapePolygon, "car",
		[]domain.Point{{X: 100, Y: 100}, {X: 140, Y: 100}, {X: 120, Y: 140}})

	rec := &domain.ImageRecord{Annotations: []domain.Annotation{rect, rot, tri}}

	// Rectangle keeps AABB hit testing anywhere in its box.
	if got := u.hitTest(rec, domain.Point{X: 10, Y: 10}); got != "rect" {
		t.Errorf("rect center hit = %q, want rect", got)
	}
	// Rotated rect: dead center hits, but an AABB corner outside the rotated
	// outline (67,33) must miss.
	if got := u.hitTest(rec, domain.Point{X: 50, Y: 50}); got != "rot" {
		t.Errorf("rotated center hit = %q, want rot", got)
	}
	if got := u.hitTest(rec, domain.Point{X: 67, Y: 33}); got != "" {
		t.Errorf("rotated empty corner hit = %q, want none", got)
	}
	// Polygon: inside hits, its bbox corner misses.
	if got := u.hitTest(rec, domain.Point{X: 120, Y: 120}); got != "tri" {
		t.Errorf("polygon center hit = %q, want tri", got)
	}
	if got := u.hitTest(rec, domain.Point{X: 135, Y: 135}); got != "" {
		t.Errorf("polygon empty corner hit = %q, want none", got)
	}
}
