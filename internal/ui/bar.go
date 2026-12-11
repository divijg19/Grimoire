package ui

// BarFill returns how many cells to fill for cur/max in a bar of the given
// width. It rounds up so any positive value shows at least one cell, and
// clamps to the bar bounds.
func BarFill(cur, maxV, width int) int {
	if width <= 0 || maxV <= 0 || cur <= 0 {
		return 0
	}
	filled := (cur*width + maxV - 1) / maxV
	if filled < 1 {
		filled = 1
	}
	if filled > width {
		filled = width
	}
	return filled
}
