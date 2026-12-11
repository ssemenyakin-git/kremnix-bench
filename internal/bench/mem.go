package bench

import (
	"runtime"
	"time"
)

// Memory copies a buffer until d elapses. The returned MB/s counts both
// the read and the write (bytes moved = 2 × buffer × iterations).
// One MB is 10^6 bytes. The buffer is touched before the timer starts.
func Memory(bytes int, d time.Duration) int64 {
	if bytes < 1<<20 {
		bytes = 1 << 20
	}
	if d < time.Millisecond {
		d = time.Millisecond
	}
	src := make([]byte, bytes)
	dst := make([]byte, bytes)
	for i := 0; i < len(src); i += 4096 {
		src[i] = byte(i)
	}
	copy(dst, src)
	deadline := time.Now().Add(d)
	start := time.Now()
	var iters int
	var sink byte
	for {
		copy(dst, src)
		sink += dst[0] + dst[len(dst)-1]
		iters++
		if !time.Now().Before(deadline) {
			break
		}
	}
	elapsed := time.Since(start)
	runtime.KeepAlive(sink)
	if elapsed <= 0 || iters < 1 {
		return 0
	}
	moved := float64(iters) * float64(bytes) * 2
	return roundPositive(moved / elapsed.Seconds() / 1e6)
}
