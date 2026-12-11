//go:build linux

package sysinfo

import (
	"context"
	"os"
	"os/exec"
	"time"
)

func cpuBrand() string {
	b, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return ""
	}
	return parseCPUBrand(string(b))
}

func ramBytes() uint64 {
	b, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}
	return parseMemTotal(string(b))
}

func gpuName() string {
	path, err := exec.LookPath("lspci")
	if err != nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, path, "-mm").Output()
	if err != nil {
		return ""
	}
	return parseLSPCI(string(out))
}
