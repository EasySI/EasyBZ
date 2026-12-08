package ui

import (
	"image"
	"image/color"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// ---------- text ----------

func (u *UI) label(size float32, weight font.Weight, col color.NRGBA, s string) material.LabelStyle {
	l := material.Label(u.theme, unit.Sp(size), s)
	l.Font.Typeface = fontFamily
	l.Font.Weight = weight
	l.Color = col
	return l
}

func (u *UI) text(size float32, weight font.Weight, col color.NRGBA, s string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return u.label(size, weight, col, s).Layout(gtx)
	}
}

func (u *UI) textTrunc(size float32, weight font.Weight, col color.NRGBA, s string, maxLines int) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		l := u.label(size, weight, col, s)
		l.MaxLines = maxLines
		l.Truncator = "…"
		return l.Layout(gtx)
	}
}

func (u *UI) textEnd(size float32, weight font.Weight, col color.NRGBA, s string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		l := u.label(size, weight, col, s)
		l.Alignment = text.End
		return l.Layout(gtx)
	}
}

// ---------- flex helpers ----------

func rigid(w layout.Widget) layout.FlexChild  { return layout.Rigid(w) }
func flexed(w layout.Widget) layout.FlexChild { return layout.Flexed(1, w) }
func gapW(d unit.Dp) layout.FlexChild         { return layout.Rigid(layout.Spacer{Width: d}.Layout) }
func gapH(d unit.Dp) layout.FlexChild         { return layout.Rigid(layout.Spacer{Height: d}.Layout) }

// spacerFlex fills the leftover space along a Flex main axis, pushing following
// children to the far end. layout.Spacer reports the allotted (min) size, so the
// Flex advances past it; an empty Widget returning zero would not.
func spacerFlex() layout.FlexChild { return layout.Flexed(1, layout.Spacer{}.Layout) }

func (u *UI) row(align layout.Alignment, children ...layout.FlexChild) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: align}.Layout(gtx, children...)
	}
}

func (u *UI) col(children ...layout.FlexChild) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	}
}

func (u *UI) spacerW(d unit.Dp) layout.Widget {
	return layout.Spacer{Width: d}.Layout
}

func (u *UI) spacerH(d unit.Dp) layout.Widget {
	return layout.Spacer{Height: d}.Layout
}

func (u *UI) inset(t, r, b, l unit.Dp, w layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: t, Right: r, Bottom: b, Left: l}.Layout(gtx, w)
	}
}

func (u *UI) gap(d unit.Dp) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Dimensions{Size: image.Pt(gtx.Dp(d), 0)}
	}
}

// maxWidth reports a usable width for full-bleed widgets.
func maxWidth(gtx layout.Context) int {
	w := gtx.Constraints.Max.X
	if w > 1<<20 {
		w = gtx.Constraints.Min.X
	}
	return w
}

// ---------- primitives ----------

func (u *UI) dot(size int, col color.NRGBA) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		sz := image.Pt(size, size)
		paint.FillShape(gtx.Ops, col, clip.UniformRRect(image.Rect(0, 0, size, size), size/2).Op(gtx.Ops))
		return layout.Dimensions{Size: sz}
	}
}

func (u *UI) icon(name string, size unit.Dp, col color.NRGBA) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Dimensions{Size: u.paintIcon(gtx, name, gtx.Dp(size), col)}
	}
}

func (u *UI) iconText(name string, iconPx, gap unit.Dp, col color.NRGBA, label layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			rigid(u.icon(name, iconPx, col)),
			gapW(gap),
			rigid(label),
		)
	}
}

func (u *UI) hdivider(w int, col color.NRGBA) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		paint.FillShape(gtx.Ops, col, clip.Rect(image.Rect(0, 0, w, 1)).Op())
		return layout.Dimensions{Size: image.Pt(w, 1)}
	}
}

func (u *UI) vdivider(h unit.Dp, col color.NRGBA) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		hpx := gtx.Dp(h)
		paint.FillShape(gtx.Ops, col, clip.Rect(image.Rect(0, 0, 1, hpx)).Op())
		return layout.Dimensions{Size: image.Pt(1, hpx)}
	}
}

// ---------- boxes ----------

type boxStyle struct {
	minW, minH  unit.Dp
	padX, padY  unit.Dp
	radius      unit.Dp
	bg, border  color.NRGBA
	hover       color.NRGBA
	fillX, midX bool
}

func (u *UI) box(st boxStyle, content layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		hpx := gtx.Dp(st.minH)
		padX, padY := gtx.Dp(st.padX), gtx.Dp(st.padY)
		maxW := maxWidth(gtx)
		if st.fillX && maxW > 0 {
			// Constrain the content's wrap width, but let it keep its natural
			// (min) width so that midX can centre short content: forcing Min to
			// the full width would make a label stretch and left-align instead.
			gtx.Constraints.Max.X = max(0, maxW-2*padX)
			gtx.Constraints.Min.X = 0
		}
		macro := op.Record(gtx.Ops)
		cdims := content(gtx)
		call := macro.Stop()

		totalW := cdims.Size.X + 2*padX
		if st.fillX && maxW > totalW {
			totalW = maxW
		}
		if mw := gtx.Dp(st.minW); mw > totalW {
			totalW = mw
		}
		totalH := max(cdims.Size.Y+2*padY, hpx)
		if st.bg.A != 0 || st.border.A != 0 {
			strokeRR(gtx, image.Pt(totalW, totalH), gtx.Dp(st.radius), 1, st.border, st.bg)
		}
		x := padX
		if st.midX {
			x = (totalW - cdims.Size.X) / 2
		}
		y := (totalH - cdims.Size.Y) / 2
		off := op.Offset(image.Pt(x, y)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		off.Pop()
		return layout.Dimensions{Size: image.Pt(totalW, totalH)}
	}
}

// clicked reports whether ck was clicked and requests one more frame so the
// state change made by the caller is reflected. Our custom widgets (unlike
// material.Button) do not schedule a repaint on their own, and screen/modal
// decisions are read before the click is processed, so without this the UI
// would appear frozen until the next pointer move.
func (u *UI) clicked(gtx layout.Context, ck *widget.Clickable) bool {
	if !ck.Clicked(gtx) {
		return false
	}
	gtx.Execute(op.InvalidateCmd{})
	return true
}

func (u *UI) clickBox(key string, st boxStyle, on func(), content layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		ck := u.clk(key)
		if u.clicked(gtx, ck) && on != nil {
			on()
		}
		s := st
		if ck.Hovered() && st.hover.A != 0 && st.bg.A != 0 {
			s.bg = st.hover
		}
		return ck.Layout(gtx, u.box(s, content))
	}
}

// ---------- buttons ----------

type btnKind int

const (
	btnSecondary btnKind = iota
	btnPrimary
	btnGhost
	btnDanger
	btnSoft
)

type btnSize int

const (
	btnNormal btnSize = iota
	btnSmall
	btnLarge
)

func (u *UI) button(key, label, iconName string, kind btnKind, sz btnSize, on func()) layout.Widget {
	var h, padX, radius, iconPx unit.Dp
	size := float32(12.5)
	switch sz {
	case btnSmall:
		h, padX, radius, iconPx, size = 29, 10, 7, 14, 11.5
	case btnLarge:
		h, padX, radius, iconPx, size = 40, 18, 9, 16, 13
	default:
		h, padX, radius, iconPx = 34, 14, 8, 15
	}
	fontW := font.Medium

	return func(gtx layout.Context) layout.Dimensions {
		ck := u.clk(key)
		if u.clicked(gtx, ck) && on != nil {
			on()
		}
		hov := ck.Hovered()
		p := u.pal
		var bg, border, fg color.NRGBA
		switch kind {
		case btnPrimary:
			bg, border, fg = p.Primary, p.Primary, p.White
			if hov {
				bg = mix(p.Primary, p.Black, 0.12)
				border = bg
			}
		case btnGhost:
			bg, border, fg = color.NRGBA{}, color.NRGBA{}, p.Text2
			if hov {
				bg = p.Panel3
			}
		case btnDanger:
			bg, border, fg = p.Panel, c(0xfecaca), c(0xdc2626)
			if hov {
				bg = p.RedSoft
			}
		case btnSoft:
			bg, border, fg = p.PrimarySoft, p.PrimaryBorder, p.Primary
			if hov {
				bg = mix(p.PrimarySoft, p.PrimaryBorder, 0.4)
			}
		default:
			bg, border, fg = p.Panel, p.Border2, p.Text2
			if hov {
				bg = p.Panel2
				border = c(0xc4cbd6)
			}
		}
		txt := u.text(size, fontW, fg, label)
		var content layout.Widget
		if iconName != "" && label != "" {
			content = u.row(layout.Middle, rigid(u.icon(iconName, iconPx, fg)), gapW(7), rigid(txt))
		} else if iconName != "" {
			content = u.icon(iconName, iconPx, fg)
		} else {
			content = txt
		}
		minW := unit.Dp(0)
		if label == "" {
			minW = h
			padX = 0
		}
		// A flexed child is handed an exact width (Min.X == Max.X). Fill that
		// width and centre the content so a row of equally-flexed buttons lines
		// up cleanly; without fillX the box would add its padding on top of the
		// exact width and overflow to the right.
		exact := gtx.Constraints.Max.X > 0 && gtx.Constraints.Min.X == gtx.Constraints.Max.X
		return ck.Layout(gtx, u.box(boxStyle{
			minW: minW, minH: h, padX: padX, radius: radius,
			bg: bg, border: border, fillX: exact, midX: label == "" || exact,
		}, content))
	}
}

func (u *UI) iconButton(key, iconName string, size unit.Dp, col color.NRGBA, on func()) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		ck := u.clk(key)
		if u.clicked(gtx, ck) && on != nil {
			on()
		}
		bg := color.NRGBA{}
		if ck.Hovered() {
			bg = u.pal.Panel3
		}
		return ck.Layout(gtx, u.box(boxStyle{
			minW: size, minH: size, radius: 7, bg: bg, midX: true,
		}, u.icon(iconName, size*2/3, col)))
	}
}

// ---------- pills / badges / keys ----------

type pillKind int

const (
	pillGray pillKind = iota
	pillGreen
	pillAmber
	pillRed
	pillBlue
	pillIndigo
)

func (u *UI) pill(text string, kind pillKind, withDot bool) layout.Widget {
	p := u.pal
	var fg, bg color.NRGBA
	switch kind {
	case pillGreen:
		fg, bg = p.GreenText, p.GreenSoft
	case pillAmber:
		fg, bg = p.AmberText, p.AmberSoft
	case pillRed:
		fg, bg = p.RedText, p.RedSoft
	case pillBlue:
		fg, bg = p.BlueText, p.BlueSoft
	case pillIndigo:
		fg, bg = p.Primary, p.PrimarySoft
	default:
		fg, bg = p.Text2, p.Panel3
	}
	return func(gtx layout.Context) layout.Dimensions {
		return u.box(boxStyle{minH: 21, padX: 8, radius: 11, bg: bg}, func(gtx layout.Context) layout.Dimensions {
			children := make([]layout.FlexChild, 0, 3)
			if withDot {
				children = append(children, rigid(u.dot(6, fg)), gapW(5))
			}
			children = append(children, rigid(u.text(10.5, font.SemiBold, fg, text)))
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, children...)
		})(gtx)
	}
}

func (u *UI) badge(text string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return u.box(boxStyle{minW: 18, minH: 18, padX: 5, radius: 5, bg: u.pal.Panel3, midX: true}, u.text(10.5, font.SemiBold, u.pal.Text2, text))(gtx)
	}
}

func (u *UI) keyCap(text string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		h := 20
		minW := 20
		macro := op.Record(gtx.Ops)
		dims := layout.Inset{Left: unit.Dp(5), Right: unit.Dp(5)}.Layout(gtx, u.text(10, font.SemiBold, u.pal.Text2, text))
		call := macro.Stop()
		w := max(minW, dims.Size.X)
		strokeRR(gtx, image.Pt(w, h), 5, 1, u.pal.Border2, u.pal.Panel)
		paint.FillShape(gtx.Ops, u.pal.Border2, clip.Rect(image.Rect(0, h-1, w, h)).Op())
		off := op.Offset(image.Pt((w-dims.Size.X)/2, (h-dims.Size.Y)/2)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		off.Pop()
		return layout.Dimensions{Size: image.Pt(w, h)}
	}
}

// ---------- toggle / checkbox ----------

func (u *UI) toggle(key string, on bool, onChange func(bool)) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		ck := u.clk(key)
		if u.clicked(gtx, ck) && onChange != nil {
			on = !on
			onChange(on)
		}
		return ck.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			w, h := 32, 18
			col := c(0xd1d5db)
			if on {
				col = u.pal.Primary
			}
			if u.dark && !on {
				col = u.pal.Border2
			}
			knob := 14
			x := 2
			if on {
				x = w - knob - 2
			}
			macro := op.Record(gtx.Ops)
			paint.FillShape(gtx.Ops, col, clip.UniformRRect(image.Rect(0, 0, w, h), h/2).Op(gtx.Ops))
			paint.FillShape(gtx.Ops, u.pal.White, clip.UniformRRect(image.Rect(x, 2, x+knob, 2+knob), knob/2).Op(gtx.Ops))
			macro.Stop()
			return layout.Dimensions{Size: image.Pt(w, h)}
		})
	}
}

func (u *UI) checkbox(key string, on bool, onChange func(bool)) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		ck := u.clk(key)
		if u.clicked(gtx, ck) && onChange != nil {
			on = !on
			onChange(on)
		}
		return ck.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			sz := 15
			bg := u.pal.Panel
			border := u.pal.Border2
			if on {
				bg, border = u.pal.Primary, u.pal.Primary
			}
			macro := op.Record(gtx.Ops)
			strokeRR(gtx, image.Pt(sz, sz), 4, 1, border, bg)
			if on {
				off := op.Offset(image.Pt(3, 3)).Push(gtx.Ops)
				u.paintIcon(gtx, "check", 9, u.pal.White)
				off.Pop()
			}
			macro.Stop()
			return layout.Dimensions{Size: image.Pt(sz, sz)}
		})
	}
}

// ---------- progress / slider ----------

func (u *UI) progress(pct float32, height unit.Dp) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		w := maxWidth(gtx)
		h := gtx.Dp(height)
		bg := c(0xeceff4)
		if u.dark {
			bg = c(0x232b38)
		}
		paint.FillShape(gtx.Ops, bg, clip.UniformRRect(image.Rect(0, 0, w, h), h/2).Op(gtx.Ops))
		fw := int(float32(w) * pct)
		if fw > 0 {
			defer clip.UniformRRect(image.Rect(0, 0, fw, h), h/2).Push(gtx.Ops).Pop()
			paint.LinearGradientOp{
				Stop1:  f32.Pt(0, 0),
				Color1: u.pal.Primary,
				Stop2:  f32.Pt(float32(w), 0),
				Color2: u.pal.Cyan,
			}.Add(gtx.Ops)
			paint.PaintOp{}.Add(gtx.Ops)
		}
		return layout.Dimensions{Size: image.Pt(w, h)}
	}
}

func (u *UI) slider(key string, value float32) layout.Widget {
	f := u.fl(key)
	if f.Value == 0 {
		f.Value = value
	}
	return func(gtx layout.Context) layout.Dimensions {
		s := material.Slider(u.theme, f)
		s.Color = u.pal.Primary
		s.FingerSize = 18
		s.Axis = layout.Horizontal
		return layout.Inset{Top: unit.Dp(2), Bottom: unit.Dp(2)}.Layout(gtx, s.Layout)
	}
}
