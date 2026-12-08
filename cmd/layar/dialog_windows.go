package main

import (
	"fmt"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

type comObject struct{ table *[29]uintptr }

//go:uintptrescapes
func (object *comObject) call(method int, arguments ...uintptr) uintptr {
	arguments = append([]uintptr{uintptr(unsafe.Pointer(object))}, arguments...)
	result, _, _ := syscall.SyscallN(object.table[method], arguments...)
	runtime.KeepAlive(object)
	return result
}

func comFailure(result uintptr) bool { return uint32(result)&0x80000000 != 0 }

func createFolderDialog() (*comObject, error) {
	class := windows.GUID{Data1: 0xdc1c5a9c, Data2: 0xe88a, Data3: 0x4dde, Data4: [8]byte{0xa5, 0xa1, 0x60, 0xf8, 0x2a, 0x20, 0xae, 0xf7}}
	iid := windows.GUID{Data1: 0xd57c7288, Data2: 0xd4ad, Data3: 0x4768, Data4: [8]byte{0xbe, 0x02, 0x9d, 0x96, 0x95, 0x32, 0xd9, 0x60}}
	var dialog *comObject
	result, _, _ := syscall.NewLazyDLL("ole32.dll").NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&class)), 0, 1, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&dialog)))
	if comFailure(result) {
		return nil, fmt.Errorf("Could not create the folder picker (0x%x).", uint32(result))
	}
	var options uint32
	result = dialog.call(10, uintptr(unsafe.Pointer(&options)))
	if !comFailure(result) {
		result = dialog.call(9, uintptr(options|0x20|0x40|0x800|0x8))
	}
	if comFailure(result) {
		dialog.call(2)
		return nil, fmt.Errorf("Could not prepare the folder picker (0x%x).", uint32(result))
	}
	return dialog, nil
}

func pickScrcpy(owner uintptr) (string, error) {
	ole := syscall.NewLazyDLL("ole32.dll")
	initialized, _, _ := ole.NewProc("CoInitializeEx").Call(0, 2)
	if comFailure(initialized) {
		return "", fmt.Errorf("The folder picker is unavailable (0x%x).", uint32(initialized))
	}
	defer ole.NewProc("CoUninitialize").Call()
	dialog, err := createFolderDialog()
	if err != nil {
		return "", err
	}
	defer dialog.call(2)
	title, _ := syscall.UTF16PtrFromString("Choose the folder containing scrcpy.exe and adb.exe")
	result := dialog.call(17, uintptr(unsafe.Pointer(title)))
	runtime.KeepAlive(title)
	if comFailure(result) {
		return "", fmt.Errorf("Could not set the folder picker title (0x%x).", uint32(result))
	}
	result = dialog.call(3, owner)
	if uint32(result) == 0x800704c7 {
		return "", nil
	}
	if comFailure(result) {
		return "", fmt.Errorf("The folder picker failed (0x%x).", uint32(result))
	}
	var selected *comObject
	result = dialog.call(20, uintptr(unsafe.Pointer(&selected)))
	if comFailure(result) {
		return "", fmt.Errorf("Could not read the selected folder (0x%x).", uint32(result))
	}
	defer selected.call(2)
	var display *uint16
	result = selected.call(5, 0x80058000, uintptr(unsafe.Pointer(&display)))
	if comFailure(result) {
		return "", fmt.Errorf("Could not read the folder location (0x%x).", uint32(result))
	}
	defer ole.NewProc("CoTaskMemFree").Call(uintptr(unsafe.Pointer(display)))
	return filepath.Join(windows.UTF16PtrToString(display), "scrcpy.exe"), nil
}

func openAuthor(owner uintptr) error {
	operation, _ := syscall.UTF16PtrFromString("open")
	address, _ := syscall.UTF16PtrFromString("https://github.com/reinharrt")
	result, _, _ := syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(owner, uintptr(unsafe.Pointer(operation)), uintptr(unsafe.Pointer(address)), 0, 0, 1)
	if result <= 32 {
		return fmt.Errorf("Could not open the browser (%d).", result)
	}
	return nil
}
