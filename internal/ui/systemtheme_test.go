package ui

import (
	"testing"

	"gioui.org/widget/material"
)

// TestSyncTheme verifies explicit light/dark preferences and that "system"
// resolves through the OS dark-mode detector.
func TestSyncTheme(t *testing.T) {
	orig := systemPrefersDark
	defer func() { systemPrefersDark = orig }()
	systemPrefersDark = func() bool { return false }

	u := New(material.NewTheme())

	u.cfg.Theme = "dark"
	u.syncTheme()
	if !u.dark {
		t.Error("dark theme should set u.dark")
	}

	u.cfg.Theme = "light"
	u.syncTheme()
	if u.dark {
		t.Error("light theme should clear u.dark")
	}

	systemPrefersDark = func() bool { return true }
	u.cfg.Theme = "system"
	u.syncTheme()
	if !u.dark {
		t.Error("system theme should follow a dark OS setting")
	}

	systemPrefersDark = func() bool { return false }
	u.syncTheme()
	if u.dark {
		t.Error("system theme should follow a light OS setting")
	}
}
