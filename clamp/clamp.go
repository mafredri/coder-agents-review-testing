// Package clamp limits values to a range.
package clamp

// Int returns v limited to [lo, hi].
func Int(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// Percent returns part as a percentage of total.
func Percent(part, total int) int {
	return part * 100 / total
}
