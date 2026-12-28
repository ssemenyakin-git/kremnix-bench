//go:build !linux && !darwin && !windows

package sysinfo

func collectHardware() Hardware { return Hardware{} }

func RefreshMemory() (Hardware, bool) { return Hardware{}, false }
