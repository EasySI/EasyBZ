//go:build darwin

package ui

import (
	"os/exec"
	"strings"
)

// detectSystemDark queries the global AppleInterfaceStyle preference; macOS
// reports "Dark" when the user has enabled dark mode (and an error when light).
func detectSystemDark() bool {
	out, err := exec.Command("defaults", "read", "-g", "AppleInterfaceStyle").Output()
	if err != nil {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(string(out)), "Dark")
}
