package ui

import (
	"image"
	"image/color"
	"testing"
)

func TestPaintMaskCircleBounds(t *testing.T) {
	buf := image.NewRGBA(image.Rect(0, 0, 100, 80))
	paintMaskCircle(buf, 50, 40, 5, color.NRGBA{R: 0xff, A: 0x90}, false)
	x0, y0, x1, y1, ok := maskBoundsOf(buf)
	if !ok {
		t.Fatal("expected painted bounds")
	}
	if x0 != 45 || y0 != 35 || x1 != 55 || y1 != 45 {
		t.Fatalf("bounds = (%d,%d)-(%d,%d), want (45,35)-(55,45)", x0, y0, x1, y1)
	}
	if a := buf.RGBAAt(50, 40).A; a == 0 {
		t.Fatal("center pixel should be painted")
	}
}

func TestPaintMaskLineConnects(t *testing.T) {
	buf := image.NewRGBA(image.Rect(0, 0, 100, 20))
	paintMaskLine(buf, 10, 10, 90, 10, 3, color.NRGBA{R: 0xff, A: 0x90}, false)
	x0, _, x1, _, ok := maskBoundsOf(buf)
	if !ok {
		t.Fatal("expected painted bounds")
	}
	if x0 > 7 || x1 < 92 {
		t.Fatalf("line bounds = %d..%d, want to span the stroke", x0, x1)
	}
}

func TestEraseClearsAndCollapses(t *testing.T) {
	buf := image.NewRGBA(image.Rect(0, 0, 40, 40))
	paintMaskCircle(buf, 20, 20, 6, color.NRGBA{R: 0xff, A: 0x90}, false)
	paintMaskCircle(buf, 20, 20, 6, color.NRGBA{}, true)
	if _, _, _, _, ok := maskBoundsOf(buf); ok {
		t.Fatal("erasing the only stroke should leave the mask empty")
	}
}

func TestBrushRadiusScalesToImage(t *testing.T) {
	if r := maskBrushRadius(320, 240); r < 6 {
		t.Fatalf("small image radius = %d, want >= 6", r)
	}
	if r := maskBrushRadius(8000, 6000); r > 48 {
		t.Fatalf("huge image radius = %d, want <= 48", r)
	}
}
