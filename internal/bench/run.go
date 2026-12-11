package bench

import (
	"context"
	"runtime"
	"time"
)

// Config is a full run. DefaultConfig matches the public v0.1 timings.
type Config struct {
	Threads    int
	Warmup     time.Duration
	ST         time.Duration
	MT         time.Duration
	Mem        time.Duration
	MemBytes   int
	DiskBytes  int
	DiskBlock  int
	DiskMaxSeq time.Duration
	DiskRand   time.Duration
	TempDir    string
	Log        func(phase string)
}

// Result is the measured payload. Disk is nil when the disk test failed.
type Result struct {
	ST       int64
	MT       int64
	Mem      int64
	Disk     *DiskScore
	DiskErr  string
	Extra    map[string]float64
	AIModel  string
	Warnings []string
}

// DefaultConfig is the v0.1 run: short enough to finish well under two
// minutes even when sequential disk I/O is capped.
func DefaultConfig(threads int, ramBytes uint64) Config {
	if threads < 1 {
		threads = 1
	}
	if threads > 512 {
		threads = 512
	}
	memB := 64 << 20
	if ramBytes > 0 && ramBytes < 2<<30 {
		memB = 16 << 20
	}
	return Config{
		Threads:    threads,
		Warmup:     300 * time.Millisecond,
		ST:         4 * time.Second,
		MT:         6 * time.Second,
		Mem:        3 * time.Second,
		MemBytes:   memB,
		DiskBytes:  64 << 20,
		DiskBlock:  1 << 20,
		DiskMaxSeq: 15 * time.Second,
		DiskRand:   4 * time.Second,
	}
}

// Run executes warmup, st, mt, memory, disk, then any registered optional
// tests. A disk failure is returned in Result and does not fail the run.
// st, mt and mem must be positive; otherwise Run returns an error.
func Run(ctx context.Context, cfg Config) (Result, error) {
	var res Result
	if cfg.Threads < 1 {
		cfg.Threads = 1
	}
	if cfg.Threads > 512 {
		cfg.Threads = 512
	}
	if runtime.GOMAXPROCS(0) < cfg.Threads {
		runtime.GOMAXPROCS(cfg.Threads)
	}
	if err := ctx.Err(); err != nil {
		return res, err
	}
	cfg.log("warmup")
	_ = Throughput(1, cfg.Warmup)
	if err := ctx.Err(); err != nil {
		return res, err
	}
	cfg.log("st")
	res.ST = Throughput(1, cfg.ST)
	if err := ctx.Err(); err != nil {
		return res, err
	}
	cfg.log("mt")
	res.MT = Throughput(cfg.Threads, cfg.MT)
	if err := ctx.Err(); err != nil {
		return res, err
	}
	cfg.log("mem")
	res.Mem = Memory(cfg.MemBytes, cfg.Mem)
	if err := ctx.Err(); err != nil {
		return res, err
	}
	disk, err := Disk(DiskConfig{
		Dir:    cfg.TempDir,
		Bytes:  cfg.DiskBytes,
		Block:  cfg.DiskBlock,
		MaxSeq: cfg.DiskMaxSeq,
		Rand:   cfg.DiskRand,
		Log:    cfg.Log,
	})
	if err != nil {
		res.DiskErr = err.Error()
	} else {
		res.Disk = &disk
	}
	for _, opt := range optionalTests() {
		if err := ctx.Err(); err != nil {
			return res, err
		}
		cfg.log(opt.Name())
		fields, model, err := opt.Run(ctx)
		if err != nil {
			res.Warnings = append(res.Warnings, opt.Name()+": "+err.Error())
			continue
		}
		mergeOptional(&res, fields, model)
	}
	if res.ST <= 0 || res.MT <= 0 || res.Mem <= 0 {
		return res, errScore
	}
	return res, nil
}

func (c Config) log(phase string) {
	if c.Log != nil {
		c.Log(phase)
	}
}
