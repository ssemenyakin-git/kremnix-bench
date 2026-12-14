// Package sysinfo reads a few cheap facts about the machine.
package sysinfo

import "runtime"

// Info is what the bench payload needs besides the scores.
// PCores, ECores and MaxMHz are zero when the OS did not report them.
type Info struct {
	CPUBrand  string
	Threads   int
	RAMBytes  uint64
	RAMGB     int
	OS        string
	Arch      string
	GPU       string
	GPUs      []string
	OnBattery bool
	IsVM      bool
	PCores    int
	ECores    int
	MaxMHz    int
}

// Collect reads CPU, memory, OS and, when it is cheap, the GPU name.
// The CPU brand is normalised to the catalogue form before it is returned.
func Collect() Info {
	raw := cpuBrand()
	p, e, hybrid := hybridCores()
	if !hybrid {
		p, e = 0, 0
	}
	mhz, ok := cpuMaxMHz()
	if !ok {
		mhz = mhzFromBrand(raw)
	}
	if mhz < 1 || mhz > 20000 {
		mhz = 0
	}
	ram := ramBytes()
	gpus := SelectGPUs(gpuNames())
	return Info{
		CPUBrand:  NormalizeCPUBrand(raw),
		Threads:   Threads(),
		RAMBytes:  ram,
		RAMGB:     RAMGB(ram),
		OS:        OSName(runtime.GOOS),
		Arch:      ArchName(runtime.GOARCH),
		GPU:       JoinGPUs(gpus),
		GPUs:      gpus,
		OnBattery: onBattery(),
		IsVM:      isVM(),
		PCores:    boundCount(p),
		ECores:    boundCount(e),
		MaxMHz:    mhz,
	}
}

// PrimaryGPU is the first adapter after filtering, kept for the
// single-string gpu_renderer field.
func (info Info) PrimaryGPU() string {
	if len(info.GPUs) == 0 {
		return ""
	}
	return info.GPUs[0]
}

func boundCount(n int) int {
	if n < 1 || n > 512 {
		return 0
	}
	return n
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
