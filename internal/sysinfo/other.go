//go:build !linux && !darwin && !windows

package sysinfo

func cpuBrand() string { return "" }

func ramBytes() uint64 { return 0 }

func gpuName() string { return "" }
