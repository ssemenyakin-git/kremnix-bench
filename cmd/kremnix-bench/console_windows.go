//go:build windows

package main

import "golang.org/x/sys/windows"

func prepareConsole() {
	const cpUTF8 = 65001
	kernel32 := windows.NewLazySystemDLL("kernel32.dll")
	kernel32.NewProc("SetConsoleOutputCP").Call(cpUTF8)
	kernel32.NewProc("SetConsoleCP").Call(cpUTF8)
}
