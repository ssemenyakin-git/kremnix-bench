package bench

import (
	"testing"
	"time"
)

func TestStepDeterministic(t *testing.T) {
	a := step(1, 1000)
	b := step(1, 1000)
	if a == 0 || a != b {
		t.Fatalf("%x %x", a, b)
	}
	if step(2, 1000) == a {
		t.Fatal("seed ignored")
	}
}

func TestThroughputShort(t *testing.T) {
	st := Throughput(1, 30*time.Millisecond)
	mt := Throughput(2, 30*time.Millisecond)
	if st <= 0 || mt <= 0 {
		t.Fatalf("st=%d mt=%d", st, mt)
	}
}
