package main

import (
	"github.com/ssemenyakin-git/kremnix-bench/internal/bench"
	"github.com/ssemenyakin-git/kremnix-bench/internal/submit"
	"github.com/ssemenyakin-git/kremnix-bench/internal/sysinfo"
)

func buildPayload(info sysinfo.Info, res bench.Result) submit.Payload {
	return submit.New(submit.Input{
		AppVersion:   version,
		OS:           info.OS,
		Arch:         info.Arch,
		RAMGB:        info.RAMGB,
		Threads:      info.Threads,
		PCores:       info.PCores,
		ECores:       info.ECores,
		MaxMHz:       info.MaxMHz,
		GPURenderer:  info.PrimaryGPU(),
		GPUList:      info.GPUs,
		OnBattery:    info.OnBattery,
		IsVM:         info.IsVM,
		OSName:       info.OSName,
		OSVersion:    info.OSVersion,
		RAMModules:   info.RAMModules,
		RAMType:      info.RAMType,
		RAMMHz:       info.RAMMHz,
		GPUSharedGB:  info.GPUSharedGB,
		DiskModel:    info.DiskModel,
		DiskType:     info.DiskType,
		CPUBrand:     info.CPUBrand,
		ST:           res.ST,
		MT:           res.MT,
		Mem:          res.Mem,
		DiskSeqRead:  diskField(res, 0),
		DiskSeqWrite: diskField(res, 1),
		DiskRand4k:   diskField(res, 2),
		GPU:          extraFloat(res, "gpu"),
		AIPP:         extraFloat(res, "ai_pp"),
		AITG:         extraFloat(res, "ai_tg"),
		AIModel:      res.AIModel,
	})
}
