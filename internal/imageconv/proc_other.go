//go:build !windows

package imageconv

import "os/exec"

// noWindow is a no-op on non-Windows platforms, which have no console-window
// concept for child processes.
func noWindow(cmd *exec.Cmd) {}
