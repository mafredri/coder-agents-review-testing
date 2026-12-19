// Package mathx has small integer helpers.
package mathx

// Abs returns the absolute value of v.
func Abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// Max returns the larger of a and b.
func Max(a, b int) int {
	if a > b {
		return b
	}
	return a
}
