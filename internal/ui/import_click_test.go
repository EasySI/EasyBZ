package ui

import (
	"image"
	"path/filepath"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"github.com/EasySI/EasyBZ/internal/session"
)

// TestStartImportPaths checks the import entry point: with a workspace open it
// goes straight to the folder picker, otherwise it shows the explanatory dialog.
func TestStartImportPaths(t *testing.T) {
	u := New(material.NewTheme())
	u.startImport()
	if u.modal != ModalImport {
		t.Fatalf("without a session modal = %v, want ModalImport", u.modal)
	}

	s, err := session.Create(filepath.Join(t.TempDir(), "ws"), "ws", "", true)
	if err != nil {
		t.Fatal(err)
	}
	u.sess = s
	u.modal = ModalNone
	u.startImport()
	if u.modal != ModalBrowse {
		t.Fatalf("with a session modal = %v, want ModalBrowse", u.modal)
	}
	if u.browse == nil {
		t.Fatal("folder picker state was not created")
	}
}

// TestEmptyCanvasClickOpensImport guards the workspace's empty-state area: the
// whole frame is an import target. The canvas input area must not shadow it when
// no image is active, which previously swallowed the click.
func TestEmptyCanvasClickOpensImport(t *testing.T) {
	s, err := session.Create(filepath.Join(t.TempDir(), "ws"), "ws", "", true)
	if err != nil {
		t.Fatal(err)
	}
	u := New(material.NewTheme())
	u.sess = s
	u.screen = ScreenWorkspace
	u.mode = ModeDetection

	var r input.Router
	var ops op.Ops
	const W, H = 1440, 900
	frame := func() {
		ops.Reset()
		gtx := layout.Context{
			Ops:         &ops,
			Constraints: layout.Exact(image.Pt(W, H)),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Now:         time.Now(),
			Source:      r.Source(),
		}
		u.Layout(gtx)
		r.Frame(&ops)
	}
	frame()
	frame()
	// Canvas centre: the sidebar is 258 wide, the right panel 322, and the
	// letterboxed 16:9 frame sits in the middle of the remaining area.
	pos := f32.Pt(688, 516)
	r.Queue(
		pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: pos, PointerID: 1},
		pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos, PointerID: 1},
	)
	frame()
	r.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: pos, PointerID: 1})
	frame()
	frame()
	if u.modal != ModalBrowse {
		t.Fatalf("canvas click modal = %v, want ModalBrowse", u.modal)
	}
}
