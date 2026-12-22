package ff

import (
	"os/exec"
	"syscall"
)

// hideWindow keeps a console from flashing up for each frame.
func hideWindow(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }
