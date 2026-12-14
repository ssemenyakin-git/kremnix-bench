//go:build !linux && !darwin && !windows

package sysinfo

func cpuBrand() string { return "" }

func ramBytes() uint64 { return 0 }

func gpuNames() []string { return nil }

func onBattery() bool { return false }

func isVM() bool { return false }

func hybridCores() (int, int, bool) { return 0, 0, false }

func cpuMaxMHz() (int, bool) { return 0, false }
