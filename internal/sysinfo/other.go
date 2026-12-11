//go:build !linux && !darwin && !windows

package sysinfo

func cpuBrand() string { return "" }

func ramBytes() uint64 { return 0 }

func gpuName() string { return "" }

func hybridCores() (int, int, bool) { return 0, 0, false }

func cpuMaxMHz() (int, bool) { return 0, false }
