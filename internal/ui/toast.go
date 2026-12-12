package ui

import (
	"time"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// toastTTL is how long a transient toast stays on screen before auto-hiding.
const toastTTL = 6 * time.Second

// notify shows a transient message at the top of the window. Failures use
// noticeAmber, successes noticeGreen. It requests a frame so the toast appears
// even when the caller would not otherwise redraw.
func (u *UI) notify(kind noticeKind, iconName, msg string) {
	if msg == "" {
		return
	}
	u.toastMsg = msg
	u.toastKind = kind
	u.toastIcon = iconName
	u.toastUntil = time.Now().Add(toastTTL)
	if u.onDecoded != nil {
		u.onDecoded()
	}
}

// toastVisible reports whether a toast should be drawn, expiring it in place
// once its deadline has passed.
func (u *UI) toastVisible() bool {
	if u.toastMsg == "" {
		return false
	}
	if !u.toastUntil.IsZero() && time.Now().After(u.toastUntil) {
		u.toastMsg = ""
		return false
	}
	return true
}

// toastOverlay draws the toast near the top-centre of the window. Only the
// toast body registers pointer input, so the rest of the UI stays clickable.
func (u *UI) toastOverlay() layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		size := gtx.Constraints.Max
		// Schedule a frame at expiry so the toast disappears without input.
		if !u.toastUntil.IsZero() {
			gtx.Execute(op.InvalidateCmd{At: u.toastUntil})
		}
		ck := u.clk("toast.dismiss")
		if u.clicked(gtx, ck) {
			u.toastMsg = ""
		}
		if u.toastMsg == "" {
			return layout.Dimensions{Size: size}
		}
		bg, border, fg := u.noticeColors(u.toastKind)
		body := func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(54)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				if w := gtx.Dp(560); gtx.Constraints.Max.X > w {
					gtx.Constraints.Max.X = w
				}
				padX := gtx.Dp(14)
				gtx.Constraints.Max.X = max(0, gtx.Constraints.Max.X-2*padX)
				gtx.Constraints.Min.X = 0
				return ck.Layout(gtx, u.box(
					boxStyle{minH: 36, padX: 14, padY: 10, radius: 10, bg: bg, border: border},
					func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
							rigid(u.icon(u.toastIcon, 15, fg)),
							gapW(9),
							flexed(u.text(11.5, font.Normal, fg, u.toastMsg)),
						)
					}))
			})
		}
		return layout.Stack{Alignment: layout.N}.Layout(gtx,
			layout.Stacked(func(gtx layout.Context) layout.Dimensions {
				return layout.Dimensions{Size: size}
			}),
			layout.Stacked(body),
		)
	}
}
