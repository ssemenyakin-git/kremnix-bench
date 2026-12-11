//go:build !linux && !darwin && !windows

package bench

import "os"

func openDirect(path string) (*os.File, bool, error) {
	f, err := openBuffered(path)
	return f, false, err
}

func adviseDontNeed(f *os.File) {}
