//go:build !gui

package main

import (
	"fmt"
	"os"
)

func runGUI() int {
	fmt.Fprintln(os.Stderr, "Эта сборка без графического интерфейса. Соберите с -tags gui или запустите официальный файл из GitHub Actions.")
	fmt.Fprintln(os.Stderr, "This build has no GUI. Build with -tags gui, or run the official GitHub Actions artifact.")
	return 1
}
