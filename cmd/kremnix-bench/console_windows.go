//go:build windows

package main

import (
	"os"

	"golang.org/x/sys/windows"
)

func prepareConsole() {
	const cpUTF8 = 65001
	kernel32 := windows.NewLazySystemDLL("kernel32.dll")
	kernel32.NewProc("SetConsoleOutputCP").Call(cpUTF8)
	kernel32.NewProc("SetConsoleCP").Call(cpUTF8)
}

// attachParentConsole connects a window-subsystem binary to the console
// it was launched from, so --cli still prints when the GUI build is used.
// A normal console-subsystem build already has a console; AttachConsole
// fails and the existing handles stay in place.
func attachParentConsole() {
	kernel32 := windows.NewLazySystemDLL("kernel32.dll")
	const attachParentProcess = ^uintptr(0)
	r, _, _ := kernel32.NewProc("AttachConsole").Call(attachParentProcess)
	if r == 0 {
		return
	}
	if f := stdFile(windows.STD_INPUT_HANDLE, "stdin"); f != nil {
		os.Stdin = f
	}
	if f := stdFile(windows.STD_OUTPUT_HANDLE, "stdout"); f != nil {
		os.Stdout = f
	}
	if f := stdFile(windows.STD_ERROR_HANDLE, "stderr"); f != nil {
		os.Stderr = f
	}
}

func stdFile(kind uint32, name string) *os.File {
	h, err := windows.GetStdHandle(kind)
	if err != nil || h == 0 || h == windows.InvalidHandle {
		return nil
	}
	return os.NewFile(uintptr(h), name)
}
