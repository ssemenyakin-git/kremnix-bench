package bench

import (
	"context"
	"math"
	"sync"
)

// Optional is a later subtest. v0.1 registers none.
//
// Run returns raw API fields. The keys that are kept are "gpu" (GFLOP/s),
// "ai_pp" and "ai_tg" (tokens/s). aiModel is sent as ai_model when an AI
// field is present. GPU compute and llama.cpp belong in a later version;
// register an implementation from main with Register before Run.
type Optional interface {
	Name() string
	Run(ctx context.Context) (fields map[string]float64, aiModel string, err error)
}

var (
	optMu sync.Mutex
	opts  []Optional
)

// Register adds an optional subtest. Call it before Run.
func Register(t Optional) {
	if t == nil {
		return
	}
	optMu.Lock()
	opts = append(opts, t)
	optMu.Unlock()
}

func optionalTests() []Optional {
	optMu.Lock()
	defer optMu.Unlock()
	out := make([]Optional, len(opts))
	copy(out, opts)
	return out
}

func resetOptional() {
	optMu.Lock()
	opts = nil
	optMu.Unlock()
}

func mergeOptional(res *Result, fields map[string]float64, model string) {
	for _, key := range []string{"gpu", "ai_pp", "ai_tg"} {
		v, ok := fields[key]
		if !ok || v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			continue
		}
		if res.Extra == nil {
			res.Extra = map[string]float64{}
		}
		res.Extra[key] = v
	}
	if model != "" {
		if _, ok := res.Extra["ai_pp"]; ok {
			res.AIModel = model
		} else if _, ok := res.Extra["ai_tg"]; ok {
			res.AIModel = model
		}
	}
}
