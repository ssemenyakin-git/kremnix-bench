package bench

import (
	"testing"
	"time"
)

func TestMemoryShort(t *testing.T) {
	got := Memory(1<<20, 20*time.Millisecond)
	if got <= 0 {
		t.Fatal(got)
	}
}
