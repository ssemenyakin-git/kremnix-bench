package bench

import (
	"os"
	"testing"
	"time"
)

func TestFillPattern(t *testing.T) {
	b := make([]byte, 1<<16)
	fillPattern(b)
	seen := map[byte]struct{}{}
	for _, c := range b {
		seen[c] = struct{}{}
	}
	if len(seen) < 200 {
		t.Fatalf("entropy %d", len(seen))
	}
}

func TestDiskSmall(t *testing.T) {
	dir := t.TempDir()
	score, err := Disk(DiskConfig{
		Dir:    dir,
		Bytes:  1 << 20,
		Block:  1 << 20,
		MaxSeq: time.Second,
		Rand:   40 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	if score.SeqRead <= 0 || score.SeqWrite <= 0 || score.Rand4K <= 0 {
		t.Fatalf("%+v", score)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("temp file left behind: %d", len(entries))
	}
}

func TestDirectUnsupported(t *testing.T) {
	if directUnsupported(nil) {
		t.Fatal("nil")
	}
	if !directUnsupported(os.ErrInvalid) && !directUnsupported(syscallEINVAL()) {
		t.Fatal("expected invalid to be unsupported")
	}
}

func syscallEINVAL() error {
	return os.NewSyscallError("write", errEINVAL())
}
