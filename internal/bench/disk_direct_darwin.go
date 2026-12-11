//go:build darwin

package bench

import (
	"os"

	"golang.org/x/sys/unix"
)

func openDirect(path string) (*os.File, bool, error) {
	f, err := openBuffered(path)
	if err != nil {
		return nil, false, err
	}
	if _, err := unix.FcntlInt(f.Fd(), unix.F_NOCACHE, 1); err != nil {
		return f, false, nil
	}
	return f, true, nil
}

func adviseDontNeed(f *os.File) {}
