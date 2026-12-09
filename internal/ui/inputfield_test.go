package ui

import (
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget/material"
)

// TestInputFieldTyping guards the regression where box() zeroed Min.X for
// fillX layouts, collapsing an empty editor to a few pixels so pointer clicks
// never focused it and typed characters were dropped.
func TestInputFieldTyping(t *testing.T) {
	run := func(name string, field func(u *UI) layout.Widget, get func(u *UI) string) {
		t.Run(name, func(t *testing.T) {
			theme := material.NewTheme()
			u := New(theme)
			w := field(u)
			var r input.Router
			var ops op.Ops
			const W, H = 400, 80
			frame := func() {
				ops.Reset()
				gtx := layout.Context{
					Ops:         &ops,
					Constraints: layout.Exact(image.Pt(W, H)),
					Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
					Now:         time.Now(),
					Source:      r.Source(),
				}
				w(gtx)
				r.Frame(&ops)
			}
			frame()
			// x=80 clears the leading search icon in searchField so the click
			// lands on the editor itself.
			pos := f32.Pt(80, 18)
			r.Queue(
				pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: pos, PointerID: 1},
				pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos, PointerID: 1},
			)
			frame()
			r.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: pos, PointerID: 1})
			frame()
			frame()
			r.Queue(key.EditEvent{Text: "abc"})
			frame()
			frame()
			if got := get(u); got != "abc" {
				t.Fatalf("editor text = %q, want abc", got)
			}
		})
	}

	run("inputField",
		func(u *UI) layout.Widget { return u.inputField("np.name", "") },
		func(u *UI) string { return u.ed("np.name").Text() })

	run("searchField",
		func(u *UI) layout.Widget { return u.searchField("lib.search", "搜索") },
		func(u *UI) string { return u.ed("lib.search").Text() })
}
