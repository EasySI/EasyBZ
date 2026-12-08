package ui

import (
	"testing"

	"gioui.org/font"
	"gioui.org/text"
	"golang.org/x/image/math/fixed"
)

func TestFontShapes(t *testing.T) {
	sh, err := loadShaper()
	if err != nil {
		t.Fatalf("loadShaper: %v", err)
	}
	samples := []string{"让标注快一点，再快一点", "EasyBZ 个人版", "新建工作区", "检测", "多边形"}
	for _, s := range samples {
		params := text.Parameters{
			Font:     font.Font{Typeface: fontFamily, Weight: font.Normal},
			PxPerEm:  fixed.I(16),
			MaxWidth: 1 << 20,
		}
		sh.LayoutString(params, s)
		var glyphs []text.Glyph
		for {
			g, ok := sh.NextGlyph()
			if !ok {
				break
			}
			glyphs = append(glyphs, g)
		}
		nonzero := 0
		for _, g := range glyphs {
			if g.Advance != 0 {
				nonzero++
			}
		}
		t.Logf("text=%q glyphs=%d advance_nonzero=%d", s, len(glyphs), nonzero)
	}
}
