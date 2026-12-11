package bench

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestDefaultBudget(t *testing.T) {
	cfg := DefaultConfig(8, 32<<30)
	worst := cfg.Warmup + cfg.ST + cfg.MT + cfg.Mem + 2*cfg.DiskMaxSeq + cfg.DiskRand
	if worst > 90*time.Second {
		t.Fatal(worst)
	}
	if cfg.ST != 4*time.Second || cfg.MT != 6*time.Second || cfg.DiskBytes != 64<<20 {
		t.Fatalf("%+v", cfg)
	}
	small := DefaultConfig(0, 1<<30)
	if small.Threads != 1 || small.MemBytes != 16<<20 {
		t.Fatalf("%+v", small)
	}
	capped := DefaultConfig(900, 0)
	if capped.Threads != 512 || capped.MemBytes != 64<<20 {
		t.Fatalf("%+v", capped)
	}
}

type fakeOpt struct{}

func (fakeOpt) Name() string { return "fake" }

func (fakeOpt) Run(context.Context) (map[string]float64, string, error) {
	return map[string]float64{"gpu": 2.5, "ai_pp": 40, "ai_tg": 0, "st": 1}, "llama-8b-q4", nil
}

func TestRunShortAndOptional(t *testing.T) {
	resetOptional()
	t.Cleanup(resetOptional)
	Register(nil)
	Register(fakeOpt{})
	res, err := Run(context.Background(), Config{
		Threads:    1,
		Warmup:     time.Millisecond,
		ST:         20 * time.Millisecond,
		MT:         20 * time.Millisecond,
		Mem:        20 * time.Millisecond,
		MemBytes:   1 << 20,
		DiskBytes:  1 << 20,
		DiskBlock:  1 << 20,
		DiskMaxSeq: time.Second,
		DiskRand:   30 * time.Millisecond,
		TempDir:    t.TempDir(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.ST <= 0 || res.MT <= 0 || res.Mem <= 0 || res.Disk == nil {
		t.Fatalf("%+v", res)
	}
	if res.Extra["gpu"] != 2.5 || res.Extra["ai_pp"] != 40 {
		t.Fatalf("extra %+v", res.Extra)
	}
	if _, ok := res.Extra["ai_tg"]; ok {
		t.Fatal("zero ai_tg should be dropped")
	}
	if _, ok := res.Extra["st"]; ok {
		t.Fatal("optional must not override st")
	}
	if res.AIModel != "llama-8b-q4" {
		t.Fatal(res.AIModel)
	}
}

func TestErrScore(t *testing.T) {
	if !errors.Is(errScore, errScore) {
		t.Fatal("sentinel")
	}
}
