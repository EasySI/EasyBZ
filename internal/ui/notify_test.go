package ui

import (
	"errors"
	"image"
	"sync/atomic"
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget/material"
)

func TestNotify(t *testing.T) {
	u := New(material.NewTheme())
	var frames atomic.Int32
	u.SetInvalidate(func() { frames.Add(1) })

	if u.toastVisible() {
		t.Fatal("no toast should be visible initially")
	}
	u.notify(noticeAmber, "alert", "导出失败")
	if !u.toastVisible() {
		t.Fatal("toast should be visible after notify")
	}
	if u.toastMsg != "导出失败" || u.toastKind != noticeAmber || u.toastIcon != "alert" {
		t.Fatalf("toast state = %q/%v/%q", u.toastMsg, u.toastKind, u.toastIcon)
	}
	if frames.Load() == 0 {
		t.Error("notify should request a frame")
	}

	// An expired toast hides and clears itself.
	u.toastUntil = time.Now().Add(-time.Second)
	if u.toastVisible() {
		t.Error("expired toast should not be visible")
	}
	if u.toastMsg != "" {
		t.Error("expired toast should be cleared")
	}
}

func TestReport(t *testing.T) {
	u := New(material.NewTheme())

	u.report("导出", nil)
	if u.toastMsg != "" {
		t.Error("nil error should not toast")
	}

	u.report("导出", errors.New("disk full"))
	if u.toastMsg != "导出失败" {
		t.Errorf("report toast = %q, want 导出失败", u.toastMsg)
	}
	if u.toastKind != noticeAmber {
		t.Errorf("failure toast kind = %v, want amber", u.toastKind)
	}
}

// TestToastLayout renders a frame with a toast active to make sure the overlay
// composes without panicking.
func TestToastLayout(t *testing.T) {
	u := New(material.NewTheme())
	u.notify(noticeGreen, "check", "已保存")
	var ops op.Ops
	gtx := layout.Context{
		Ops:         &ops,
		Constraints: layout.Exact(image.Pt(1024, 720)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
	}
	u.Layout(gtx)
}
