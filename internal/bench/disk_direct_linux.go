//go:build linux

package bench

import (
	"os"

	"golang.org/x/sys/unix"
)

func openDirect(path string) (*os.File, bool, error) {
	fd, err := unix.Open(path, unix.O_RDWR|unix.O_CREAT|unix.O_TRUNC|unix.O_DIRECT, 0o600)
	if err != nil {
		return nil, false, err
	}
	return os.NewFile(uintptr(fd), path), true, nil
}

func adviseDontNeed(f *os.File) {
	if f == nil {
		return
	}
	_ = unix.Fadvise(int(f.Fd()), 0, 0, unix.FADV_DONTNEED)
}
