package bench

import "syscall"

func errEINVAL() error {
	return syscall.EINVAL
}
