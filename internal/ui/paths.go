package ui

import (
	"image"
	"image/color"
	"math"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
)

func pathOf(gtx layout.Context, pts []f32.Point, closePath bool) clip.PathSpec {
	var p clip.Path
	p.Begin(gtx.Ops)
	if len(pts) == 0 {
		return p.End()
	}
	p.MoveTo(pts[0])
	for _, pt := range pts[1:] {
		p.LineTo(pt)
	}
	if closePath {
		p.Close()
	}
	return p.End()
}

// fillPolygon paints a closed polygon.
func fillPolygon(gtx layout.Context, pts []f32.Point, col color.NRGBA) {
	if len(pts) < 3 {
		return
	}
	paint.FillShape(gtx.Ops, col, clip.Outline{Path: pathOf(gtx, pts, true)}.Op())
}

// strokePolygon outlines a closed polygon.
func strokePolygon(gtx layout.Context, pts []f32.Point, width float32, col color.NRGBA) {
	if len(pts) < 2 {
		return
	}
	paint.FillShape(gtx.Ops, col, clip.Stroke{Path: pathOf(gtx, pts, true), Width: width}.Op())
}

// strokePolyline outlines an open polyline.
func strokePolyline(gtx layout.Context, pts []f32.Point, width float32, col color.NRGBA) {
	if len(pts) < 2 {
		return
	}
	paint.FillShape(gtx.Ops, col, clip.Stroke{Path: pathOf(gtx, pts, false), Width: width}.Op())
}

// fillCircle paints a filled circle at c.
func fillCircle(gtx layout.Context, c f32.Point, r float32, col color.NRGBA) {
	if r <= 0 {
		return
	}
	paint.FillShape(gtx.Ops, col, clip.UniformRRect(
		image.Rect(int(c.X-r), int(c.Y-r), int(c.X+r), int(c.Y+r)), int(r)).Op(gtx.Ops))
}

// strokeCircle paints a circular ring outline.
func strokeCircle(gtx layout.Context, c f32.Point, r, width float32, col color.NRGBA) {
	const steps = 48
	pts := make([]f32.Point, 0, steps)
	for i := 0; i < steps; i++ {
		a := float32(i) / steps * 2 * math.Pi
		pts = append(pts, f32.Pt(c.X+r*float32(math.Cos(float64(a))), c.Y+r*float32(math.Sin(float64(a)))))
	}
	paint.FillShape(gtx.Ops, col, clip.Stroke{Path: pathOf(gtx, pts, true), Width: width}.Op())
}

// ringSegment paints an annulus segment between two angles (radians).
func ringSegment(gtx layout.Context, c f32.Point, rIn, rOut, a0, a1 float32, col color.NRGBA) {
	if a1 <= a0 || rOut <= rIn {
		return
	}
	segs := int(math.Ceil(float64((a1 - a0) / 0.08)))
	if segs < 2 {
		segs = 2
	}
	outer := make([]f32.Point, 0, segs+1)
	inner := make([]f32.Point, 0, segs+1)
	for i := 0; i <= segs; i++ {
		a := a0 + (a1-a0)*float32(i)/float32(segs)
		ca, sa := float32(math.Cos(float64(a))), float32(math.Sin(float64(a)))
		outer = append(outer, f32.Pt(c.X+rOut*ca, c.Y+rOut*sa))
		inner = append(inner, f32.Pt(c.X+rIn*ca, c.Y+rIn*sa))
	}
	pts := make([]f32.Point, 0, len(outer)+len(inner))
	pts = append(pts, outer...)
	for i := len(inner) - 1; i >= 0; i-- {
		pts = append(pts, inner[i])
	}
	fillPolygon(gtx, pts, col)
}

// ellipsePoints returns a closed ellipse sampled at n points, useful for masks.
func ellipsePoints(c f32.Point, rx, ry float32, n int) []f32.Point {
	pts := make([]f32.Point, 0, n)
	for i := 0; i < n; i++ {
		a := float32(i) / float32(n) * 2 * math.Pi
		pts = append(pts, f32.Pt(c.X+rx*float32(math.Cos(float64(a))), c.Y+ry*float32(math.Sin(float64(a)))))
	}
	return pts
}

// roundedRectPoints returns the corner points of a rectangle for polygon fills.
func quadPoints(r image.Rectangle) []f32.Point {
	return []f32.Point{
		f32.Pt(float32(r.Min.X), float32(r.Min.Y)),
		f32.Pt(float32(r.Max.X), float32(r.Min.Y)),
		f32.Pt(float32(r.Max.X), float32(r.Max.Y)),
		f32.Pt(float32(r.Min.X), float32(r.Max.Y)),
	}
}
