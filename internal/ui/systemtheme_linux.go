//go:build linux

package ui

import (
	"os/exec"
	"strings"
)

// detectSystemDark asks GNOME/GTK for the preferred colour scheme. It prefers
// the freedesktop color-scheme (prefer-dark/prefer-light) and falls back to the
// GTK theme name. Non-GNOME desktops report an error and default to light.
func detectSystemDark() bool {
	if out, err := exec.Command("gsettings", "get", "org.gnome.desktop.interface",
		"color-scheme").Output(); err == nil {
		s := strings.ToLower(string(out))
		if strings.Contains(s, "dark") {
			return true
		}
		if strings.Contains(s, "light") {
			return false
		}
	}
	if out, err := exec.Command("gsettings", "get", "org.gnome.desktop.interface",
		"gtk-theme").Output(); err == nil {
		return strings.Contains(strings.ToLower(string(out)), "dark")
	}
	return false
}
