package app

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
	"unsafe"
)

const isWindows = true

func prepareCommand(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}

var user32 = syscall.NewLazyDLL("user32.dll")
var enumWindows = user32.NewProc("EnumWindows")
var windowProcess = user32.NewProc("GetWindowThreadProcessId")
var postMessage = user32.NewProc("PostMessageW")
var stopWindow = syscall.NewCallback(func(window, processID uintptr) uintptr {
	var pid uint32
	windowProcess.Call(window, uintptr(unsafe.Pointer(&pid)))
	if pid == uint32(processID) {
		sent, _, _ := postMessage.Call(window, 0x0010, 0, 0)
		if sent != 0 {
			return 0
		}
	}
	return 1
})

func requestStop(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return os.ErrProcessDone
	}
	enumerated, _, _ := enumWindows.Call(stopWindow, uintptr(cmd.Process.Pid))
	if enumerated != 0 {
		return errors.New("The scrcpy window is not available yet.")
	}
	return nil
}
