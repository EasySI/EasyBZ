package domain

import (
	"encoding/json"
	"time"
)

type ShapeType string

const (
	ShapeRectangle   ShapeType = "rectangle"
	ShapePolygon     ShapeType = "polygon"
	ShapePoint       ShapeType = "point"
	ShapePolyline    ShapeType = "polyline"
	ShapeRotatedRect ShapeType = "rotated_rect"
	ShapeMask        ShapeType = "mask"
)

// Point is a 2D point in image pixel coordinates. It is encoded as [x, y].
type Point struct {
	X, Y float64
}

func (p Point) MarshalJSON() ([]byte, error) {
	return json.Marshal([2]float64{p.X, p.Y})
}

func (p *Point) UnmarshalJSON(data []byte) error {
	var v [2]float64
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	p.X, p.Y = v[0], v[1]
	return nil
}

// Size is a 2D size in image pixels. It is encoded as [w, h].
type Size struct {
	W, H float64
}

func (s Size) MarshalJSON() ([]byte, error) {
	return json.Marshal([2]float64{s.W, s.H})
}

func (s *Size) UnmarshalJSON(data []byte) error {
	var v [2]float64
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	s.W, s.H = v[0], v[1]
	return nil
}

// Annotation is a single shape drawn on an image.
type Annotation struct {
	ID         string         `json:"id"`
	Type       ShapeType      `json:"type"`
	Label      string         `json:"label"`
	Points     []Point        `json:"points,omitempty"`
	Center     *Point         `json:"center,omitempty"`
	Size       *Size          `json:"size,omitempty"`
	Angle      float64        `json:"angle,omitempty"`
	Closed     bool           `json:"closed,omitempty"`
	MaskPath   string         `json:"maskPath,omitempty"`
	Encoding   string         `json:"encoding,omitempty"`
	Attributes map[string]any `json:"attributes,omitempty"`
	Confidence *float64       `json:"confidence,omitempty"`
	Visible    bool           `json:"visible"`
	Locked     bool           `json:"locked"`
	CreatedAt  time.Time      `json:"createdAt"`
	UpdatedAt  time.Time      `json:"updatedAt"`
}

func NewAnnotation(id string, typ ShapeType, label string, points []Point) Annotation {
	now := time.Now().UTC()
	return Annotation{
		ID:        id,
		Type:      typ,
		Label:     label,
		Points:    points,
		Visible:   true,
		CreatedAt: now,
		UpdatedAt: now,
	}
}
