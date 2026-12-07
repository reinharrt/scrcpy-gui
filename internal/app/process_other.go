//go:build !windows

package app

import (
	"os"
	"os/exec"
)

const isWindows = false

func prepareCommand(cmd *exec.Cmd) {}
func requestStop(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return os.ErrProcessDone
	}
	return cmd.Process.Signal(os.Interrupt)
}
