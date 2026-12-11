package ui

import "testing"

func TestBarFill(t *testing.T) {
	cases := []struct {
		cur, maxV, width, want int
	}{
		{0, 10, 5, 0},
		{1, 10, 5, 1}, // rounds up instead of showing zero
		{5, 10, 5, 3},
		{10, 10, 5, 5},
		{99, 10, 5, 5},
		{-1, 10, 5, 0},
		{1, 0, 5, 0},
		{1, 10, 0, 0},
	}
	for _, tc := range cases {
		if got := BarFill(tc.cur, tc.maxV, tc.width); got != tc.want {
			t.Fatalf("BarFill(%d,%d,%d) = %d, want %d", tc.cur, tc.maxV, tc.width, got, tc.want)
		}
	}
}
