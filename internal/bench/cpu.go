package bench

import (
	"runtime"
	"sync"
	"time"
)

// RoundsPerChunk is the inner-loop length of one timed step.
// A score is (steps × RoundsPerChunk) / seconds.
const RoundsPerChunk = 65536

// step is the whole single-thread and multi-thread workload.
// The dependency chain stops the compiler from deleting it.
//
//go:noinline
func step(x uint64, rounds int) uint64 {
	for i := 0; i < rounds; i++ {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		x *= 0x2545F4914F6CDD1D
	}
	return x
}

// Throughput runs the integer workload on threads goroutines until d
// elapses and returns iterations per second, summed across threads.
func Throughput(threads int, d time.Duration) int64 {
	if threads < 1 {
		threads = 1
	}
	if d < time.Millisecond {
		d = time.Millisecond
	}
	startCh := make(chan struct{})
	parts := make([]struct {
		chunks int
		acc    uint64
	}, threads)
	var wg sync.WaitGroup
	wg.Add(threads)
	// Set before starting workers so the deadline is only read afterwards.
	deadline := time.Now().Add(d)
	for i := 0; i < threads; i++ {
		id := i
		go func() {
			defer wg.Done()
			<-startCh
			acc := uint64(id)*0x9E3779B97F4A7C15 + 1
			chunks := 0
			for {
				acc = step(acc, RoundsPerChunk)
				chunks++
				if !time.Now().Before(deadline) {
					break
				}
			}
			parts[id].chunks = chunks
			parts[id].acc = acc
		}()
	}
	start := time.Now()
	close(startCh)
	wg.Wait()
	elapsed := time.Since(start)
	if elapsed <= 0 {
		return 0
	}
	var chunks int
	var sink uint64
	for _, p := range parts {
		chunks += p.chunks
		sink += p.acc
	}
	runtime.KeepAlive(sink)
	if chunks < 1 {
		return 0
	}
	total := int64(chunks) * int64(RoundsPerChunk)
	return roundPositive(float64(total) / elapsed.Seconds())
}
