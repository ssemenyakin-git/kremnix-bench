// Package sysinfo reads a few cheap facts about the machine.
package sysinfo

import (
	"runtime"
	"sync"
)

// Info is what the bench payload needs besides the scores.
// PCores, ECores and MaxMHz are zero when the OS did not report them.
type Info struct {
	CPUBrand    string
	Threads     int
	RAMBytes    uint64
	RAMGB       int
	OS          string
	Arch        string
	GPU         string
	GPUs        []string
	OnBattery   bool
	IsVM        bool
	PCores      int
	ECores      int
	MaxMHz      int
	OSName      string
	OSVersion   string
	Kernel      string
	RAMModules  []RAMModule
	RAMType     string
	RAMMHz      int
	GPUSharedGB float64
	DiskModel   string
	DiskType    string
	Unified     bool
	MemoryMore  bool
	InstalledGB float64
}

// CollectFast reads the local files and syscalls. It does not start
// processes, so the window can paint before the slower probes finish.
func CollectFast() Info {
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
	return Info{
		CPUBrand: NormalizeCPUBrand(raw),
		Threads:  Threads(),
		RAMBytes: ram,
		RAMGB:    RAMGB(ram),
		OS:       OSName(runtime.GOOS),
		Arch:     ArchName(runtime.GOARCH),
		PCores:   boundCount(p),
		ECores:   boundCount(e),
		MaxMHz:   mhz,
	}
}

// Collect reads CPU, memory, OS and, when it is cheap, the GPU name.
// The slower probes run together, each with its own short timeout.
// The CPU brand is normalised to the catalogue form before it is returned.
func Collect() Info {
	info := CollectFast()
	var (
		hw      Hardware
		gpus    []string
		battery bool
		vm      bool
		wg      sync.WaitGroup
	)
	wg.Add(2)
	go func() {
		defer wg.Done()
		defer func() { recover() }()
		gpus = SelectGPUs(gpuNames())
		battery = onBattery()
		vm = isVM()
	}()
	go func() {
		defer wg.Done()
		defer func() { recover() }()
		hw = collectHardware()
	}()
	wg.Wait()
	info.GPUs = gpus
	info.GPU = JoinGPUs(gpus)
	info.OnBattery = battery
	info.IsVM = vm
	info.Apply(hw)
	return info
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
