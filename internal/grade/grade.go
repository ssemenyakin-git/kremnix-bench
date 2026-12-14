// Package grade turns raw bench numbers into the three labels the window shows.
package grade

import "strings"

const (
	Excellent = "excellent"
	Good      = "good"
	Weak      = "weak"
)

// Normalize keeps a server grade only when it is one of the three labels.
func Normalize(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case Excellent, Good, Weak:
		return strings.ToLower(strings.TrimSpace(s))
	default:
		return ""
	}
}

// RAM grades copy speed. memMBs is the bench's MB/s figure.
// 40 GB/s and above is excellent, 20 GB/s is good, slower is weak.
// A GB/s here is memMBs / 1000, matching the number in the window.
func RAM(memMBs int64) string {
	gbps := float64(memMBs) / 1000
	switch {
	case gbps >= 40:
		return Excellent
	case gbps >= 20:
		return Good
	default:
		return Weak
	}
}

// Disk grades random 4K IOPS. Sequential read slower than 500 MB/s
// cannot be better than good, even when the small-file test is quick.
func Disk(seqReadMBs, rand4kIOPS int64) string {
	g := Weak
	switch {
	case rand4kIOPS >= 10000:
		g = Excellent
	case rand4kIOPS >= 3000:
		g = Good
	}
	if seqReadMBs < 500 && g == Excellent {
		return Good
	}
	return g
}
