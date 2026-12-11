package bench

import (
	"math"
	"testing"
)

func TestRoundPositive(t *testing.T) {
	cases := []struct {
		in   float64
		want int64
	}{
		{0, 0},
		{-3, 0},
		{math.NaN(), 0},
		{math.Inf(1), 0},
		{0.4, 1},
		{1.4, 1},
		{1.5, 2},
		{3500, 3500},
	}
	for _, tc := range cases {
		if got := roundPositive(tc.in); got != tc.want {
			t.Errorf("roundPositive(%v)=%d want %d", tc.in, got, tc.want)
		}
	}
}
