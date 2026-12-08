package ui

import (
	"image"
	"image/color"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
)

// fillRR paints an opaque rounded rectangle occupying the whole area.
func fillRR(gtx layout.Context, size image.Point, radius int, col color.NRGBA) layout.Dimensions {
	if size.X <= 0 || size.Y <= 0 {
		return layout.Dimensions{Size: size}
	}
	r := clip.RRect{
		Rect: image.Rect(0, 0, size.X, size.Y),
		NE:   radius, NW: radius, SE: radius, SW: radius,
	}
	paint.FillShape(gtx.Ops, col, r.Op(gtx.Ops))
	return layout.Dimensions{Size: size}
}

// strokeRR paints a rounded rectangle with a hairline border.
func strokeRR(gtx layout.Context, size image.Point, radius, width int, border, fill color.NRGBA) layout.Dimensions {
	if size.X <= 0 || size.Y <= 0 {
		return layout.Dimensions{Size: size}
	}
	if fill.A != 0 {
		fillRR(gtx, size, radius, fill)
	}
	r := clip.RRect{
		Rect: image.Rect(0, 0, size.X, size.Y),
		NE:   radius, NW: radius, SE: radius, SW: radius,
	}
	paint.FillShape(gtx.Ops, border, r.Op(gtx.Ops))
	inner := image.Rect(width, width, size.X-width, size.Y-width)
	ir := clip.RRect{
		Rect: inner,
		NE:   max(radius-width, 0), NW: max(radius-width, 0),
		SE: max(radius-width, 0), SW: max(radius-width, 0),
	}
	// Punch the interior back out with the fill colour (or leave the border
	// ring when the card is transparent).
	if fill.A == 0 {
		paint.FillShape(gtx.Ops, color.NRGBA{}, ir.Op(gtx.Ops))
	} else {
		paint.FillShape(gtx.Ops, fill, ir.Op(gtx.Ops))
	}
	return layout.Dimensions{Size: size}
}

// gradientRR paints a diagonal linear gradient rounded rectangle.
func gradientRR(gtx layout.Context, size image.Point, radius int, top, bottom color.NRGBA) {
	if size.X <= 0 || size.Y <= 0 {
		return
	}
	defer clip.UniformRRect(image.Rect(0, 0, size.X, size.Y), radius).Push(gtx.Ops).Pop()
	paint.LinearGradientOp{
		Stop1:  f32.Pt(0, 0),
		Color1: top,
		Stop2:  f32.Pt(float32(size.X), float32(size.Y)),
		Color2: bottom,
	}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
}

// shadow draws a soft-ish drop shadow by stacking translucent rounded rects.
func shadow(gtx layout.Context, size image.Point, radius int) {
	if size.X <= 0 || size.Y <= 0 {
		return
	}
	steps := []struct {
		expand int
		alpha  uint8
	}{
		{26, 0x0c}, {18, 0x10}, {10, 0x18}, {4, 0x1e},
	}
	for _, s := range steps {
		r := image.Rect(-s.expand, -s.expand+6, size.X+s.expand, size.Y+s.expand+6)
		rr := clip.RRect{
			Rect: r,
			NE:   radius + s.expand, NW: radius + s.expand,
			SE: radius + s.expand, SW: radius + s.expand,
		}
		paint.FillShape(gtx.Ops, color.NRGBA{A: s.alpha}, rr.Op(gtx.Ops))
	}
}

// sceneCover draws op into dst, cropping to preserve aspect ratio ("object-fit:
// cover").
func sceneCover(gtx layout.Context, img sceneImage, dst image.Rectangle) {
	if img.size.X == 0 || img.size.Y == 0 || dst.Empty() {
		return
	}
	defer clip.Rect(dst).Push(gtx.Ops).Pop()
	sx := float32(dst.Dx()) / float32(img.size.X)
	sy := float32(dst.Dy()) / float32(img.size.Y)
	s := sx
	if sy > sx {
		s = sy
	}
	w := int(float32(img.size.X) * s)
	h := int(float32(img.size.Y) * s)
	ox := dst.Min.X + (dst.Dx()-w)/2
	oy := dst.Min.Y + (dst.Dy()-h)/2
	off := op.Offset(image.Pt(ox, oy)).Push(gtx.Ops)
	tr := op.Affine(f32.NewAffine2D(s, 0, 0, 0, s, 0)).Push(gtx.Ops)
	img.op.Filter = paint.FilterLinear
	img.op.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
	tr.Pop()
	off.Pop()
}

// sceneFill stretches op across dst regardless of aspect ratio.
func sceneFill(gtx layout.Context, img sceneImage, dst image.Rectangle) {
	if img.size.X == 0 || img.size.Y == 0 || dst.Empty() {
		return
	}
	defer clip.Rect(dst).Push(gtx.Ops).Pop()
	sx := float32(dst.Dx()) / float32(img.size.X)
	sy := float32(dst.Dy()) / float32(img.size.Y)
	off := op.Offset(dst.Min).Push(gtx.Ops)
	tr := op.Affine(f32.NewAffine2D(sx, 0, 0, 0, sy, 0)).Push(gtx.Ops)
	img.op.Filter = paint.FilterLinear
	img.op.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
	tr.Pop()
	off.Pop()
}

// iconImage paints a tinted icon at an explicit pixel size at the current
// origin.
func (u *UI) paintIcon(gtx layout.Context, name string, px int, col color.NRGBA) image.Point {
	opImg, ok := u.icons.op(name, col)
	if !ok || px <= 0 {
		return image.Pt(px, px)
	}
	s := float32(px) / float32(iconCell)
	tr := op.Affine(f32.NewAffine2D(s, 0, 0, 0, s, 0)).Push(gtx.Ops)
	opImg.Filter = paint.FilterLinear
	opImg.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
	tr.Pop()
	return image.Pt(px, px)
}
