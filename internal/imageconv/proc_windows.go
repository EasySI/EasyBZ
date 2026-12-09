//go:build windows

package imageconv

import (
	"os/exec"
	"syscall"
)

// noWindow stops Windows from allocating a console window for the child
// ffmpeg process used for WebP output.
func noWindow(cmd *exec.Cmd) {
	const createNoWindow = 0x08000000 // CREATE_NO_WINDOW
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
}
