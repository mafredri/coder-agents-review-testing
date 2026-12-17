// Package interval works with half-open integer intervals [Start, End).
package interval

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// Interval is the half-open range of integers [Start, End). An interval with
// End <= Start is empty.
type Interval struct {
	Start, End int
}

// Len returns the number of integers in iv. An empty interval has length 0.
func (iv Interval) Len() int {
	return max(0, iv.End-iv.Start)
}

// Contains reports whether x is in iv.
func (iv Interval) Contains(x int) bool {
	return iv.Start <= x && x <= iv.End
}

// Intersect returns the integers that a and b have in common. ok is false
// when they have none.
func Intersect(a, b Interval) (iv Interval, ok bool) {
	s, e := max(a.Start, b.Start), min(a.End, b.End)
	if s > e {
		return Interval{}, false
	}
	return Interval{s, e}, true
}

// Merge returns the union of ivs as non-empty, non-overlapping intervals
// sorted by Start. Intervals that overlap or touch are joined. Merge does not
// modify ivs.
func Merge(ivs []Interval) []Interval {
	if len(ivs) == 0 {
		return nil
	}
	sorted := slices.Clone(ivs)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Start < sorted[j].Start })
	out := []Interval{sorted[0]}
	for _, iv := range sorted[1:] {
		last := &out[len(out)-1]
		if iv.Start <= last.End {
			last.End = max(last.End, iv.End)
			continue
		}
		out = append(out, iv)
	}
	return out
}

// Parse parses an interval written as "start-end", such as "3-7" or "-5--2".
func Parse(s string) (Interval, error) {
	a, b, ok := strings.Cut(s, "-")
	if !ok {
		return Interval{}, fmt.Errorf("interval: %q has no '-'", s)
	}
	start, err := strconv.Atoi(strings.TrimSpace(a))
	if err != nil {
		return Interval{}, fmt.Errorf("interval: start of %q: %w", s, err)
	}
	end, err := strconv.Atoi(strings.TrimSpace(b))
	if err != nil {
		return Interval{}, fmt.Errorf("interval: end of %q: %w", s, err)
	}
	return Interval{start, end}, nil
}
