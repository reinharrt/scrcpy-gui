package main

import (
	"runtime"
	"syscall"
	"testing"
	"unsafe"
)

func TestNativeFolderDialogUsesFilesystemFolders(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ole := syscall.NewLazyDLL("ole32.dll")
	initialized, _, _ := ole.NewProc("CoInitializeEx").Call(0, 2)
	if comFailure(initialized) {
		t.Fatalf("CoInitializeEx: 0x%x", uint32(initialized))
	}
	defer ole.NewProc("CoUninitialize").Call()
	dialog, err := createFolderDialog()
	if err != nil {
		t.Fatal(err)
	}
	defer dialog.call(2)
	var options uint32
	result := dialog.call(10, uintptr(unsafe.Pointer(&options)))
	if comFailure(result) {
		t.Fatalf("GetOptions: 0x%x", uint32(result))
	}
	if options&0x20 == 0 || options&0x40 == 0 {
		t.Fatalf("folder/filesystem options missing: 0x%x", options)
	}
}
