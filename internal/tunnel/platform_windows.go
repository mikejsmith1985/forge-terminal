//go:build windows

package tunnel

import (
	"os/exec"
	"syscall"
)

// hideWindow prevents the tailscale subprocess from opening a visible
// console window on Windows. Without this, Windows flashes a terminal
// window every time the tunnel is checked or started.
func hideWindow(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.HideWindow = true
	cmd.SysProcAttr.CreationFlags = 0x08000000 // CREATE_NO_WINDOW
}
