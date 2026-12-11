//go:build linux

package sysinfo

func hybridCores() (int, int, bool) {
	p, e, _, ok, _ := readLinuxCPU("/sys")
	return p, e, ok
}

func cpuMaxMHz() (int, bool) {
	_, _, mhz, _, ok := readLinuxCPU("/sys")
	return mhz, ok
}
