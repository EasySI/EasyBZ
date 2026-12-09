package ui

import (
	"image"
	"image/color"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// ---------- form fields ----------

// fieldLabel renders the bold label shown above a form control.
func (u *UI) fieldLabel(s string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Bottom: unit.Dp(6)}.Layout(gtx, u.text(12, font.SemiBold, u.pal.Text2, s))
	}
}

// field wraps a labelled control with bottom spacing.
func (u *UI) field(label string, control layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			rigid(u.fieldLabel(label)),
			rigid(control),
		)
	}
}

func (u *UI) editorState(key, value string) *widget.Editor {
	ed := u.ed(key)
	if ed.Text() == "" && value != "" {
		ed.SetText(value)
	}
	return ed
}

// inputField renders a single-line text input with a fixed height. hint is
// shown while the editor is empty.
func (u *UI) inputField(key, value, hint string) layout.Widget {
	ed := u.editorState(key, value)
	return func(gtx layout.Context) layout.Dimensions {
		return u.box(boxStyle{minH: 36, padX: 11, radius: 8, bg: u.pal.Panel,
			border: u.pal.Border2, fillX: true}, func(gtx layout.Context) layout.Dimensions {
			e := material.Editor(u.theme, ed, hint)
			e.TextSize = unit.Sp(12.5)
			e.Color = u.pal.Text
			e.HintColor = u.pal.Text3
			e.Font.Typeface = fontFamily
			// box() zeroes Min.X for fillX layouts, which collapses an empty
			// editor to a few pixels so clicks never reach its hit area. Give
			// the editor the full field width so it is focusable and typable.
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return e.Layout(gtx)
		})(gtx)
	}
}

// searchField renders an input with a leading search icon.
func (u *UI) searchField(key, hint string) layout.Widget {
	ed := u.editorState(key, "")
	return func(gtx layout.Context) layout.Dimensions {
		return u.box(boxStyle{minH: 32, padX: 10, radius: 8, bg: u.pal.Panel2,
			border: u.pal.Border2, fillX: true}, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				rigid(u.icon("search", 15, u.pal.Text3)),
				gapW(8),
				flexed(func(gtx layout.Context) layout.Dimensions {
					e := material.Editor(u.theme, ed, hint)
					e.TextSize = unit.Sp(12)
					e.Color = u.pal.Text
					e.HintColor = u.pal.Text3
					e.Font.Typeface = fontFamily
					return e.Layout(gtx)
				}),
			)
		})(gtx)
	}
}

// selectBox renders a dropdown-style control. Clicking cycles through options.
func (u *UI) selectBox(key string, options []string) layout.Widget {
	idx := u.sel(key)
	if idx >= len(options) {
		idx = 0
	}
	return func(gtx layout.Context) layout.Dimensions {
		idx = u.sel(key)
		if idx >= len(options) {
			idx = 0
		}
		return u.clickBox(key, boxStyle{minH: 36, padX: 11, radius: 8, bg: u.pal.Panel,
			border: u.pal.Border2, fillX: true, hover: u.pal.Panel2},
			func() {
				if len(options) > 0 {
					u.setSel(key, (idx+1)%len(options))
				}
			},
			func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					flexed(func(gtx layout.Context) layout.Dimensions {
						if len(options) == 0 {
							return layout.Dimensions{}
						}
						return u.text(12.5, font.Normal, u.pal.Text, options[idx])(gtx)
					}),
					rigid(u.icon("chevronDown", 14, u.pal.Text3)),
				)
			})(gtx)
	}
}

// segmented renders a pill segmented control.
func (u *UI) segmented(key string, options []string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		sel := u.sel(key)
		children := make([]layout.FlexChild, 0, len(options))
		for i, opt := range options {
			i, opt := i, opt
			children = append(children, rigid(u.clickBox(key+"."+opt,
				boxStyle{minH: 28, padX: 13, radius: 6, midX: true,
					bg: func() color.NRGBA {
						if i == sel {
							return u.pal.Panel
						}
						return color.NRGBA{}
					}()},
				func() { u.setSel(key, i) },
				func(gtx layout.Context) layout.Dimensions {
					c := u.pal.Text2
					w := font.Normal
					if i == sel {
						c = u.pal.Text
						w = font.SemiBold
					}
					return u.text(11.5, w, c, opt)(gtx)
				})))
		}
		return u.box(boxStyle{minH: 34, padX: 3, radius: 8, bg: u.pal.Panel3},
			func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, children...)
			})(gtx)
	}
}

// sectionTitle renders the small uppercase section header with a trailing rule.
func (u *UI) sectionTitle(s string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: unit.Dp(4), Bottom: unit.Dp(10)}.Layout(gtx,
			func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					rigid(u.text(11, font.Bold, u.pal.Text3, s)),
					gapW(8),
					flexed(func(gtx layout.Context) layout.Dimensions {
						paint.FillShape(gtx.Ops, u.pal.Border,
							clip.Rect(image.Rect(0, 0, maxWidth(gtx), 1)).Op())
						return layout.Dimensions{Size: image.Pt(maxWidth(gtx), 1)}
					}),
				)
			})
	}
}

type noticeKind int

const (
	noticeBlue noticeKind = iota
	noticeAmber
	noticeGreen
)

// noticeColors returns the background, border and foreground colours for a
// notice strip of the given kind.
func (u *UI) noticeColors(kind noticeKind) (bg, border, fg color.NRGBA) {
	switch kind {
	case noticeAmber:
		bg, border, fg = u.pal.AmberSoft, c(0xfde68a), c(0x92400e)
		if u.dark {
			fg = u.pal.AmberText
		}
	case noticeGreen:
		bg, border, fg = u.pal.GreenSoft, c(0xa7f3d0), c(0x065f46)
		if u.dark {
			fg = u.pal.GreenText
		}
	default:
		bg, border, fg = u.pal.BlueSoft, c(0xbfdbfe), c(0x1e40af)
		if u.dark {
			fg = u.pal.BlueText
		}
	}
	return bg, border, fg
}

// notice renders an informational strip.
func (u *UI) notice(kind noticeKind, iconName, msg string) layout.Widget {
	bg, border, fg := u.noticeColors(kind)
	return func(gtx layout.Context) layout.Dimensions {
		return u.box(boxStyle{minH: 34, padX: 11, padY: 9, radius: 8, bg: bg,
			border: border, fillX: true}, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Start}.Layout(gtx,
				rigid(u.icon(iconName, 15, fg)),
				gapW(9),
				flexed(u.text(11, font.Normal, fg, msg)),
			)
		})(gtx)
	}
}

type statCell struct {
	label, value string
	valueColor   color.NRGBA
}

// statStrip renders a divided row of statistic cells.
func (u *UI) statStrip(cells []statCell) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		children := make([]layout.FlexChild, 0, len(cells)*2)
		for i, cell := range cells {
			cell := cell
			if i > 0 {
				children = append(children, rigid(func(gtx layout.Context) layout.Dimensions {
					h := gtx.Dp(46)
					paint.FillShape(gtx.Ops, u.pal.Border, clip.Rect(image.Rect(0, 0, 1, h)).Op())
					return layout.Dimensions{Size: image.Pt(1, h)}
				}))
			}
			vc := cell.valueColor
			if vc.A == 0 {
				vc = u.pal.Text
			}
			children = append(children, flexed(func(gtx layout.Context) layout.Dimensions {
				return u.box(boxStyle{minH: 46, padX: 12, padY: 9, fillX: true}, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						rigid(u.text(9.5, font.Normal, u.pal.Text3, cell.label)),
						gapH(2),
						rigid(u.text(15, font.Bold, vc, cell.value)),
					)
				})(gtx)
			}))
		}
		return u.box(boxStyle{minH: 48, radius: 9, bg: u.pal.Panel,
			border: u.pal.Border, fillX: true}, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, children...)
		})(gtx)
	}
}

// ---------- chips / swatches ----------

func (u *UI) swatch(size int, col color.NRGBA) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		paint.FillShape(gtx.Ops, col, clip.UniformRRect(image.Rect(0, 0, size, size), size/3).Op(gtx.Ops))
		return layout.Dimensions{Size: image.Pt(size, size)}
	}
}

// labelChip renders a selectable label row entry.
func (u *UI) labelChip(key, name string, col color.NRGBA, hotkey string, active bool, on func()) layout.Widget {
	return u.clickBox(key, boxStyle{minH: 30, padX: 8, radius: 7, hover: u.pal.Panel2, fillX: true,
		bg: func() color.NRGBA {
			if active {
				return u.pal.PrimarySoft
			}
			return u.pal.Panel
		}(),
		border: func() color.NRGBA {
			if active {
				return u.pal.PrimaryBorder
			}
			return u.pal.Border
		}()}, on, func(gtx layout.Context) layout.Dimensions {
		nameW := font.Normal
		nameC := u.pal.Text
		if active {
			nameW = font.SemiBold
			nameC = u.pal.Primary
		}
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			rigid(u.swatch(9, col)),
			gapW(7),
			rigid(u.textTrunc(11.5, nameW, nameC, name, 1)),
			spacerFlex(),
			rigid(u.keySmall(hotkey)),
		)
	})
}

// radioCard renders an option card with a leading radio indicator.
func (u *UI) radioCard(key string, active bool, title, desc string, on func()) layout.Widget {
	bg := u.pal.Panel
	border := u.pal.Border
	if active {
		bg = u.pal.PrimarySoft
		border = u.pal.Primary
	}
	return u.clickBox(key, boxStyle{minH: 58, padX: 11, padY: 10, radius: 9,
		bg: bg, border: border, fillX: true}, on, func(gtx layout.Context) layout.Dimensions {
		dotCol := u.pal.Border2
		if active {
			dotCol = u.pal.Primary
		}
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Start}.Layout(gtx,
			rigid(func(gtx layout.Context) layout.Dimensions {
				defer op.Offset(image.Pt(0, 1)).Push(gtx.Ops).Pop()
				paint.FillShape(gtx.Ops, dotCol,
					clip.UniformRRect(image.Rect(0, 0, 16, 16), 8).Op(gtx.Ops))
				if active {
					paint.FillShape(gtx.Ops, u.pal.Panel,
						clip.UniformRRect(image.Rect(4, 4, 12, 12), 4).Op(gtx.Ops))
				}
				return layout.Dimensions{Size: image.Pt(16, 16)}
			}),
			gapW(9),
			flexed(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					rigid(u.text(12, font.SemiBold, u.pal.Text, title)),
					gapH(2),
					rigid(u.text(10.5, font.Normal, u.pal.Text3, desc)),
				)
			}),
		)
	})
}

// checkRow renders a checkbox followed by a label, maintaining its own state.
func (u *UI) checkRow(key, label string, initial bool) layout.Widget {
	b := u.initBool(key, initial)
	return func(gtx layout.Context) layout.Dimensions {
		ck := u.clk(key)
		if u.clicked(gtx, ck) {
			b.Value = !b.Value
		}
		return ck.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			sz := 15
			bg := u.pal.Panel
			border := u.pal.Border2
			if b.Value {
				bg, border = u.pal.Primary, u.pal.Primary
			}
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				rigid(func(gtx layout.Context) layout.Dimensions {
					strokeRR(gtx, image.Pt(sz, sz), 4, 1, border, bg)
					if b.Value {
						off := op.Offset(image.Pt(3, 3)).Push(gtx.Ops)
						u.paintIcon(gtx, "check", 9, u.pal.White)
						off.Pop()
					}
					return layout.Dimensions{Size: image.Pt(sz, sz)}
				}),
				gapW(8),
				rigid(u.text(12, font.Normal, u.pal.Text2, label)),
			)
		})
	}
}

// toggleState renders a switch whose value persists in UI state.
func (u *UI) toggleState(key string, initial bool) layout.Widget {
	b := u.initBool(key, initial)
	return func(gtx layout.Context) layout.Dimensions {
		ck := u.clk(key)
		if u.clicked(gtx, ck) {
			b.Value = !b.Value
		}
		return ck.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			w, h := 32, 18
			col := c(0xd1d5db)
			if u.dark && !b.Value {
				col = u.pal.Border2
			}
			if b.Value {
				col = u.pal.Primary
			}
			knob := 14
			x := 2
			if b.Value {
				x = w - knob - 2
			}
			paint.FillShape(gtx.Ops, col, clip.UniformRRect(image.Rect(0, 0, w, h), h/2).Op(gtx.Ops))
			paint.FillShape(gtx.Ops, u.pal.White,
				clip.UniformRRect(image.Rect(x, 2, x+knob, 2+knob), knob/2).Op(gtx.Ops))
			return layout.Dimensions{Size: image.Pt(w, h)}
		})
	}
}

// toggleRow renders a label/switch pair.
func (u *UI) toggleRow(key, label string, initial bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
			rigid(u.text(11.5, font.Normal, u.pal.Text2, label)),
			spacerFlex(),
			rigid(u.toggleState(key, initial)),
		)
	}
}

// ---------- modal shell ----------

// modalShell lays out a centered dialog with a header, body and footer.
func (u *UI) modalShell(wdp, hdp unit.Dp, iconName, title, sub string,
	body func(layout.Context) layout.Dimensions, foot func(layout.Context) layout.Dimensions) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		W, H := gtx.Dp(wdp), gtx.Dp(hdp)
		x := (gtx.Constraints.Max.X - W) / 2
		y := (gtx.Constraints.Max.Y - H) / 2
		if x < 0 {
			x = 0
		}
		if y < 0 {
			y = 0
		}
		off := op.Offset(image.Pt(x, y)).Push(gtx.Ops)
		defer off.Pop()

		// Absorb pointer events on empty dialog areas so the backdrop does not
		// close it. Laid out before the content so real controls sit on top and
		// receive their own clicks.
		ck := u.clk("modal.capture")
		ck.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Dimensions{Size: image.Pt(W, H)}
		})

		shadow(gtx, image.Pt(W, H), 14)
		strokeRR(gtx, image.Pt(W, H), 14, 1, withA(u.pal.White, 0x33), u.pal.Panel)

		clipRR := clip.UniformRRect(image.Rect(0, 0, W, H), 14).Push(gtx.Ops)

		mgtx := gtx
		mgtx.Constraints = layout.Exact(image.Pt(W, H))
		layout.Flex{Axis: layout.Vertical}.Layout(mgtx,
			rigid(func(gtx layout.Context) layout.Dimensions {
				return u.modalHead(gtx, iconName, title, sub)
			}),
			flexed(func(gtx layout.Context) layout.Dimensions {
				return body(gtx)
			}),
			rigid(func(gtx layout.Context) layout.Dimensions {
				return u.modalFoot(gtx, foot)
			}),
		)
		clipRR.Pop()

		return layout.Dimensions{Size: image.Pt(W, H)}
	}
}

func (u *UI) modalHead(gtx layout.Context, iconName, title, sub string) layout.Dimensions {
	return u.box(boxStyle{minH: 64, bg: u.pal.Panel}, func(gtx layout.Context) layout.Dimensions {
		paint.FillShape(gtx.Ops, u.pal.Border,
			clip.Rect(image.Rect(0, gtx.Constraints.Max.Y-1, gtx.Constraints.Max.X, gtx.Constraints.Max.Y)).Op())
		return layout.Inset{Left: unit.Dp(20), Right: unit.Dp(16)}.Layout(gtx,
			func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					rigid(func(gtx layout.Context) layout.Dimensions {
						return u.box(boxStyle{minW: 34, minH: 34, radius: 9, bg: u.pal.PrimarySoft, midX: true},
							u.icon(iconName, 18, u.pal.Primary))(gtx)
					}),
					gapW(12),
					rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							rigid(u.text(15.5, font.Bold, u.pal.Text, title)),
							gapH(2),
							rigid(u.text(11, font.Normal, u.pal.Text3, sub)),
						)
					}),
					spacerFlex(),
					rigid(u.clickBox("modal.close", boxStyle{minW: 30, minH: 30, radius: 7,
						hover: u.pal.Panel3, midX: true}, func() { u.modal = ModalNone },
						u.icon("close", 15, u.pal.Text3))),
				)
			})
	})(gtx)
}

func (u *UI) modalFoot(gtx layout.Context, foot func(layout.Context) layout.Dimensions) layout.Dimensions {
	return u.box(boxStyle{minH: 64, bg: u.pal.Panel2}, func(gtx layout.Context) layout.Dimensions {
		paint.FillShape(gtx.Ops, u.pal.Border, clip.Rect(image.Rect(0, 0, gtx.Constraints.Max.X, 1)).Op())
		return layout.Inset{Left: unit.Dp(20), Right: unit.Dp(20), Top: unit.Dp(12), Bottom: unit.Dp(12)}.Layout(gtx,
			func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					flexed(foot),
				)
			})
	})(gtx)
}

// modalBodyPad is the standard content padding for dialog bodies.
func modalBodyPad(c layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: unit.Dp(18), Bottom: unit.Dp(18), Left: unit.Dp(20), Right: unit.Dp(20)}.
			Layout(gtx, c)
	}
}

// spacerFlex is defined in widgets.go.
