//go:build darwin

package sysinfo

import "golang.org/x/sys/unix"

func hybridCores() (int, int, bool) {
	p, errP := unix.SysctlUint64("hw.perflevel0.physicalcpu")
	e, errE := unix.SysctlUint64("hw.perflevel1.physicalcpu")
	if errP != nil || errE != nil || p == 0 || e == 0 || p > 512 || e > 512 {
		return 0, 0, false
	}
	return int(p), int(e), true
}

func cpuMaxMHz() (int, bool) {
	for _, key := range []string{"hw.cpufrequency_max", "hw.cpufrequency"} {
		hz, err := unix.SysctlUint64(key)
		if err != nil || hz < 1_000_000 {
			continue
		}
		mhz := int(hz / 1_000_000)
		if mhz < 1 || mhz > 20000 {
			continue
		}
		return mhz, true
	}
	return 0, false
}
