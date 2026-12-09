package domain

import "math"

// Rect is an axis-aligned rectangle in image pixels.
type Rect struct {
	MinX, MinY, MaxX, MaxY float64
}

func NewRect(a, b Point) Rect {
	return Rect{
		MinX: math.Min(a.X, b.X),
		MinY: math.Min(a.Y, b.Y),
		MaxX: math.Max(a.X, b.X),
		MaxY: math.Max(a.Y, b.Y),
	}
}

func (r Rect) Width() float64  { return r.MaxX - r.MinX }
func (r Rect) Height() float64 { return r.MaxY - r.MinY }
func (r Rect) Area() float64   { return r.Width() * r.Height() }

func (p Point) Distance(q Point) float64 {
	return math.Hypot(p.X-q.X, p.Y-q.Y)
}

// Bounds returns the axis-aligned bounding box of an annotation in image pixels.
func (a Annotation) Bounds() Rect {
	switch a.Type {
	case ShapeRectangle:
		if len(a.Points) >= 2 {
			return NewRect(a.Points[0], a.Points[1])
		}
	case ShapePolygon, ShapePolyline, ShapePoint:
		if len(a.Points) > 0 {
			r := Rect{a.Points[0].X, a.Points[0].Y, a.Points[0].X, a.Points[0].Y}
			for _, p := range a.Points[1:] {
				r.MinX = math.Min(r.MinX, p.X)
				r.MinY = math.Min(r.MinY, p.Y)
				r.MaxX = math.Max(r.MaxX, p.X)
				r.MaxY = math.Max(r.MaxY, p.Y)
			}
			return r
		}
	case ShapeRotatedRect:
		if a.Center != nil && a.Size != nil {
			rad := a.Angle * math.Pi / 180
			hw := (math.Abs(a.Size.W*math.Cos(rad)) + math.Abs(a.Size.H*math.Sin(rad))) / 2
			hh := (math.Abs(a.Size.W*math.Sin(rad)) + math.Abs(a.Size.H*math.Cos(rad))) / 2
			return Rect{
				MinX: a.Center.X - hw,
				MinY: a.Center.Y - hh,
				MaxX: a.Center.X + hw,
				MaxY: a.Center.Y + hh,
			}
		}
	case ShapeMask:
		// Masks record their painted bounding box as two corner points so hit
		// testing and label placement work without decoding the mask bitmap.
		if len(a.Points) >= 2 {
			return NewRect(a.Points[0], a.Points[1])
		}
	}
	return Rect{}
}

// Valid reports whether the annotation has the minimum data required for its type.
func (a Annotation) Valid() bool {
	if a.ID == "" || a.Label == "" {
		return false
	}
	switch a.Type {
	case ShapeRectangle:
		return len(a.Points) == 2
	case ShapePolygon:
		return len(a.Points) >= 3
	case ShapePoint:
		return len(a.Points) == 1
	case ShapePolyline:
		return len(a.Points) >= 2
	case ShapeRotatedRect:
		return a.Center != nil && a.Size != nil && a.Size.W > 0 && a.Size.H > 0
	case ShapeMask:
		return a.MaskPath != ""
	default:
		return false
	}
}
