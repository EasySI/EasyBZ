package app

import (
	"log"
	"os"

	"gioui.org/app"
	"gioui.org/io/system"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"github.com/EasySI/EasyBZ/internal/ui"
	"github.com/EasySI/EasyBZ/internal/version"
)

// Run starts the GUI. It must be called from the main goroutine.
func Run() error {
	go func() {
		if err := runWindow(); err != nil {
			log.Printf("easybz: %v", err)
			os.Exit(1)
		}
		os.Exit(0)
	}()
	app.Main()
	return nil
}

func runWindow() error {
	w := new(app.Window)
	w.Option(
		app.Title("Easy标注 (EasyBZ "+version.Version+")"),
		// Draw our own frameless title bar. On platforms that cannot drop the
		// native decorations (notably X11) Gio reports Decorated=true via
		// ConfigEvent, and the UI then hides its custom window buttons.
		app.Decorated(false),
		app.Size(unit.Dp(1440), unit.Dp(900)),
		app.MinSize(unit.Dp(1180), unit.Dp(760)),
	)

	theme := material.NewTheme()
	view := ui.New(theme)
	view.SetWindowAction(func(a system.Action) { w.Perform(a) })
	// Background image decodes ask for a redraw when they complete so their
	// placeholders are replaced promptly. Window.Invalidate is concurrency-safe.
	view.SetInvalidate(w.Invalidate)

	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			view.Close()
			return e.Err
		case app.ConfigEvent:
			view.SetWindowState(e.Config.Decorated, e.Config.Mode == app.Maximized)
			w.Invalidate()
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			view.Layout(gtx)
			e.Frame(gtx.Ops)
		}
	}
}
