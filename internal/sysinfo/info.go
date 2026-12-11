// Package sysinfo reads a few cheap facts about the machine.
package sysinfo

import "runtime"

// Info is what the bench payload needs besides the scores.
type Info struct {
	CPUBrand string
	Threads  int
	RAMBytes uint64
	RAMGB    int
	OS       string
	Arch     string
	GPU      string
}

// Collect reads CPU, memory, OS and, when it is cheap, the GPU name.
func Collect() Info {
	brand := cleanText(cpuBrand(), 200)
	ram := ramBytes()
	return Info{
		CPUBrand: brand,
		Threads:  Threads(),
		RAMBytes: ram,
		RAMGB:    RAMGB(ram),
		OS:       OSName(runtime.GOOS),
		Arch:     ArchName(runtime.GOARCH),
		GPU:      cleanText(gpuName(), 160),
	}
}

// Threads is the logical processor count, capped to the API range.
func Threads() int {
	n := runtime.NumCPU()
	if n < 1 {
		n = 1
	}
	if n > 512 {
		n = 512
	}
	return n
}
