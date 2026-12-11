package bench

import "math"

// roundPositive rounds a positive rate to int64. Values in (0, 0.5)
// become 1 so a successful but tiny measurement is not reported as zero.
// Non-positive, NaN and Inf become 0.
func roundPositive(v float64) int64 {
	if v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	if v >= float64(math.MaxInt64) {
		return math.MaxInt64
	}
	n := int64(math.Round(v))
	if n < 1 {
		return 1
	}
	return n
}
