package bench

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

// DiskConfig sizes one disk measurement. Bytes and Block are rounded
// down to a multiple of 4096. MaxSeq limits sequential write and the
// matching read separately. Rand is the random-read window.
type DiskConfig struct {
	Dir    string
	Bytes  int
	Block  int
	MaxSeq time.Duration
	Rand   time.Duration
	Log    func(phase string)
}

// DiskScore is the disk part of the API payload.
type DiskScore struct {
	SeqRead  int64
	SeqWrite int64
	Rand4K   int64
	Direct   bool
}

// Disk writes a temporary file, reads it back, then does random 4 KiB
// reads at queue depth 1. The file is removed before Disk returns.
// Direct I/O is used when the OS allows it.
func Disk(cfg DiskConfig) (DiskScore, error) {
	cfg = normalizeDisk(cfg)
	dir := cfg.Dir
	if dir == "" {
		dir = os.TempDir()
	}
	path := filepath.Join(dir, fmt.Sprintf("kremnix-bench-%d-%d.dat", os.Getpid(), time.Now().UnixNano()))
	defer os.Remove(path)

	payload := aligned(cfg.Bytes, 4096)
	fillPattern(payload)

	score, err := runDisk(path, payload, cfg, true)
	if err != nil && directUnsupported(err) {
		score, err = runDisk(path, payload, cfg, false)
	}
	if err != nil {
		return DiskScore{}, err
	}
	if score.SeqRead <= 0 || score.SeqWrite <= 0 || score.Rand4K <= 0 {
		return DiskScore{}, errors.New("disk score is zero")
	}
	return score, nil
}

func normalizeDisk(cfg DiskConfig) DiskConfig {
	if cfg.Bytes < 4096 {
		cfg.Bytes = 4096
	}
	if cfg.Block < 4096 {
		cfg.Block = 4096
	}
	cfg.Bytes &^= 4095
	cfg.Block &^= 4095
	if cfg.Block > cfg.Bytes {
		cfg.Block = cfg.Bytes
	}
	if cfg.MaxSeq < 50*time.Millisecond {
		cfg.MaxSeq = 50 * time.Millisecond
	}
	if cfg.Rand < 10*time.Millisecond {
		cfg.Rand = 10 * time.Millisecond
	}
	return cfg
}

func runDisk(path string, payload []byte, cfg DiskConfig, wantDirect bool) (DiskScore, error) {
	var (
		f      *os.File
		direct bool
		err    error
	)
	if wantDirect {
		f, direct, err = openDirect(path)
	} else {
		f, err = openBuffered(path)
	}
	if err != nil {
		return DiskScore{}, err
	}
	defer f.Close()

	if cfg.Log != nil {
		cfg.Log("disk_write")
	}
	written, writeElapsed, err := writeSeq(f, payload, cfg.Block, cfg.MaxSeq)
	if err != nil {
		return DiskScore{}, err
	}
	_ = f.Sync()
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return DiskScore{}, err
	}
	adviseDontNeed(f)

	if cfg.Log != nil {
		cfg.Log("disk_read")
	}
	readN, readElapsed, err := readSeq(f, cfg.Block, written, cfg.MaxSeq)
	if err != nil {
		return DiskScore{}, err
	}

	if cfg.Log != nil {
		cfg.Log("disk_rand")
	}
	ops, randElapsed, err := readRandom(f, written, cfg.Rand)
	if err != nil {
		return DiskScore{}, err
	}

	return DiskScore{
		SeqWrite: roundPositive(float64(written) / writeElapsed.Seconds() / 1e6),
		SeqRead:  roundPositive(float64(readN) / readElapsed.Seconds() / 1e6),
		Rand4K:   roundPositive(float64(ops) / randElapsed.Seconds()),
		Direct:   direct,
	}, nil
}

func writeSeq(f *os.File, payload []byte, block int, max time.Duration) (int, time.Duration, error) {
	start := time.Now()
	written := 0
	for written < len(payload) {
		if written > 0 && time.Since(start) >= max {
			break
		}
		end := written + block
		if end > len(payload) {
			end = len(payload)
		}
		if err := writeFull(f, payload[written:end]); err != nil {
			return written, time.Since(start), err
		}
		written = end
	}
	elapsed := time.Since(start)
	if written == 0 || elapsed <= 0 {
		return written, elapsed, errors.New("short disk write")
	}
	return written, elapsed, nil
}

func readSeq(f *os.File, block, want int, max time.Duration) (int, time.Duration, error) {
	buf := aligned(block, 4096)
	start := time.Now()
	got := 0
	var sink byte
	for got < want {
		if got > 0 && time.Since(start) >= max {
			break
		}
		nwant := want - got
		if nwant > len(buf) {
			nwant = len(buf)
		}
		nwant &^= 4095
		if nwant <= 0 {
			break
		}
		n, err := f.Read(buf[:nwant])
		if n > 0 {
			sink += buf[0]
			got += n
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return got, time.Since(start), err
		}
		if n == 0 {
			return got, time.Since(start), io.ErrShortWrite
		}
	}
	elapsed := time.Since(start)
	runtimeKeep(sink)
	if got == 0 || elapsed <= 0 {
		return got, elapsed, errors.New("short disk read")
	}
	return got, elapsed, nil
}

func readRandom(f *os.File, size int, window time.Duration) (int, time.Duration, error) {
	const page = 4096
	if size < page {
		return 0, 0, errors.New("file shorter than 4 KiB")
	}
	buf := aligned(page, 4096)
	nblocks := size / page
	// xorshift so the address stream is fixed and allocation-free.
	var x uint64 = 0x123456789abcdef
	next := func() int64 {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		return int64(x % uint64(nblocks))
	}
	start := time.Now()
	deadline := start.Add(window)
	ops := 0
	var sink byte
	for {
		off := next() * page
		n, err := f.ReadAt(buf, off)
		if n > 0 {
			sink += buf[0]
			ops++
		}
		if err != nil && err != io.EOF {
			return ops, time.Since(start), err
		}
		if !time.Now().Before(deadline) {
			break
		}
	}
	elapsed := time.Since(start)
	runtimeKeep(sink)
	if ops == 0 || elapsed <= 0 {
		return ops, elapsed, errors.New("no random reads")
	}
	return ops, elapsed, nil
}

func writeFull(f *os.File, p []byte) error {
	for len(p) > 0 {
		n, err := f.Write(p)
		if n > 0 {
			p = p[n:]
		}
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
	}
	return nil
}

func openBuffered(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0o600)
}

func fillPattern(b []byte) {
	var x uint64 = 0x123456789abcdef
	for i := 0; i+8 <= len(b); i += 8 {
		x = x*6364136223846793005 + 1
		binary.LittleEndian.PutUint64(b[i:], x)
	}
	for i := len(b) &^ 7; i < len(b); i++ {
		b[i] = byte(x)
		x >>= 8
	}
}

func aligned(size, align int) []byte {
	if size <= 0 {
		size = align
	}
	if align <= 0 {
		align = 4096
	}
	buf := make([]byte, size+align)
	p := uintptr(unsafePointer(&buf[0]))
	off := int((align - int(p)%align) % align)
	return buf[off : off+size]
}

func directUnsupported(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, syscall.EINVAL) || errors.Is(err, syscall.ENOTSUP) || errors.Is(err, syscall.EOPNOTSUPP) {
		return true
	}
	var errno syscall.Errno
	if errors.As(err, &errno) {
		// Windows ERROR_INVALID_FUNCTION (1) and ERROR_INVALID_PARAMETER (87).
		if errno == 1 || errno == 87 {
			return true
		}
	}
	return false
}
