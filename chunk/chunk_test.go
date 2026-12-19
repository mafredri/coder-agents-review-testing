package chunk

import (
	"slices"
	"testing"
)

func TestSplitEven(t *testing.T) {
	got := Split([]int{1, 2, 3, 4}, 2)
	want := [][]int{{1, 2}, {3, 4}}
	if !slices.EqualFunc(got, want, slices.Equal) {
		t.Fatalf("Split = %v, want %v", got, want)
	}
}

func TestCountEven(t *testing.T) {
	if got := Count(4, 2); got != 2 {
		t.Fatalf("Count = %d, want 2", got)
	}
}
