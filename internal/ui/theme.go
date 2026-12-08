package ui

import "image/color"

// Palette mirrors the design tokens defined in docs/design/src/app.css.
type Palette struct {
	BG      color.NRGBA // window background
	Panel   color.NRGBA
	Panel2  color.NRGBA
	Panel3  color.NRGBA
	Border  color.NRGBA
	Border2 color.NRGBA

	Text  color.NRGBA
	Text2 color.NRGBA
	Text3 color.NRGBA

	Primary       color.NRGBA
	Primary2      color.NRGBA
	PrimarySoft   color.NRGBA
	PrimaryBorder color.NRGBA

	Green     color.NRGBA
	GreenSoft color.NRGBA
	GreenText color.NRGBA
	Amber     color.NRGBA
	AmberSoft color.NRGBA
	AmberText color.NRGBA
	Red       color.NRGBA
	RedSoft   color.NRGBA
	RedText   color.NRGBA
	Blue      color.NRGBA
	BlueSoft  color.NRGBA
	BlueText  color.NRGBA
	Cyan      color.NRGBA
	Purple    color.NRGBA
	Pink      color.NRGBA

	Canvas    color.NRGBA
	CanvasDot color.NRGBA

	White color.NRGBA
	Black color.NRGBA
}

// c converts an 0xRRGGBB literal to an opaque colour.
func c(v uint32) color.NRGBA {
	return color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 0xFF}
}

// withA replaces the alpha channel of col.
func withA(col color.NRGBA, a uint8) color.NRGBA {
	col.A = a
	return col
}

// mix blends a and b, t in [0,1].
func mix(a, b color.NRGBA, t float32) color.NRGBA {
	lerp := func(x, y uint8) uint8 {
		return uint8(float32(x) + (float32(y)-float32(x))*t)
	}
	return color.NRGBA{R: lerp(a.R, b.R), G: lerp(a.G, b.G), B: lerp(a.B, b.B), A: lerp(a.A, b.A)}
}

func lightPalette() Palette {
	return Palette{
		BG:      c(0xeef1f6),
		Panel:   c(0xffffff),
		Panel2:  c(0xf8fafc),
		Panel3:  c(0xf1f5f9),
		Border:  c(0xe6e9ef),
		Border2: c(0xd7dce5),

		Text:  c(0x111827),
		Text2: c(0x4b5563),
		Text3: c(0x98a1b2),

		Primary:       c(0x4f46e5),
		Primary2:      c(0x6366f1),
		PrimarySoft:   c(0xeef2ff),
		PrimaryBorder: c(0xc7d2fe),

		Green:     c(0x10b981),
		GreenSoft: c(0xecfdf5),
		GreenText: c(0x047857),
		Amber:     c(0xf59e0b),
		AmberSoft: c(0xfffbeb),
		AmberText: c(0xb45309),
		Red:       c(0xef4444),
		RedSoft:   c(0xfef2f2),
		RedText:   c(0xb91c1c),
		Blue:      c(0x3b82f6),
		BlueSoft:  c(0xeff6ff),
		BlueText:  c(0x1d4ed8),
		Cyan:      c(0x06b6d4),
		Purple:    c(0x8b5cf6),
		Pink:      c(0xec4899),

		Canvas:    c(0xe8ebf1),
		CanvasDot: c(0xcbd2dd),

		White: c(0xffffff),
		Black: c(0x0f172a),
	}
}

func darkPalette() Palette {
	p := lightPalette()
	p.BG = c(0x0d1117)
	p.Panel = c(0x151a22)
	p.Panel2 = c(0x1a202a)
	p.Panel3 = c(0x222a36)
	p.Border = c(0x252d3a)
	p.Border2 = c(0x303a49)

	p.Text = c(0xe6e9ef)
	p.Text2 = c(0xb1bac8)
	p.Text3 = c(0x7d8798)

	p.Primary = c(0x818cf8)
	p.Primary2 = c(0x6366f1)
	p.PrimarySoft = c(0x1e2440)
	p.PrimaryBorder = c(0x3b4470)

	p.GreenSoft = c(0x0c2b22)
	p.GreenText = c(0x34d399)
	p.AmberSoft = c(0x2b2110)
	p.AmberText = c(0xfbbf24)
	p.RedSoft = c(0x2b1417)
	p.RedText = c(0xf87171)
	p.BlueSoft = c(0x14213a)
	p.BlueText = c(0x93c5fd)

	p.Canvas = c(0x0b0f15)
	p.CanvasDot = c(0x1e2633)

	return p
}
