//go:build darwin

package sysinfo

import (
	"context"
	"os/exec"
	"time"

	"golang.org/x/sys/unix"
)

func cpuBrand() string {
	s, err := unix.Sysctl("machdep.cpu.brand_string")
	if err != nil {
		return ""
	}
	return s
}

func ramBytes() uint64 {
	n, err := unix.SysctlUint64("hw.memsize")
	if err != nil {
		return 0
	}
	return n
}

func gpuNames() []string {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "system_profiler", "SPDisplaysDataType", "-json").Output()
	if err != nil {
		return nil
	}
	return parseDisplaysJSON(out)
}

func onBattery() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "pmset", "-g", "batt").Output()
	if err != nil {
		return false
	}
	return OnBatteryPMSet(string(out))
}

func isVM() bool {
	n, err := unix.SysctlUint32("kern.hv_vmm_present")
	if err != nil {
		return false
	}
	return n != 0
}
