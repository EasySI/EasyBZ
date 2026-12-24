//go:build windows

package video

import (
	"os/exec"
	"syscall"
)

// noWindow stops Windows from allocating a console window for the child
// ffmpeg/ffprobe process. EasyBZ itself is a GUI-subsystem binary, so without
// this every spawned console tool pops up a black terminal.
func noWindow(cmd *exec.Cmd) {
	const createNoWindow = 0x08000000 // CREATE_NO_WINDOW
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
}
