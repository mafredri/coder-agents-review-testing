package interval

import (
	"slices"
	"testing"
)

func TestLen(t *testing.T) {
	if got := (Interval{2, 7}).Len(); got != 5 {
		t.Fatalf("Len = %d, want 5", got)
	}
}

func TestContains(t *testing.T) {
	iv := Interval{2, 7}
	for _, x := range []int{2, 3, 6} {
		if !iv.Contains(x) {
			t.Errorf("Contains(%d) = false, want true", x)
		}
	}
	if iv.Contains(1) {
		t.Error("Contains(1) = true, want false")
	}
}

func TestIntersect(t *testing.T) {
	got, ok := Intersect(Interval{1, 5}, Interval{3, 9})
	if !ok || got != (Interval{3, 5}) {
		t.Fatalf("Intersect = %v, %v, want {3 5}, true", got, ok)
	}
	if _, ok := Intersect(Interval{1, 2}, Interval{4, 6}); ok {
		t.Fatal("Intersect of disjoint intervals reported ok")
	}
}

func TestMerge(t *testing.T) {
	got := Merge([]Interval{{5, 8}, {1, 3}, {2, 4}})
	want := []Interval{{1, 4}, {5, 8}}
	if !slices.Equal(got, want) {
		t.Fatalf("Merge = %v, want %v", got, want)
	}
}

func TestParse(t *testing.T) {
	got, err := Parse("3-7")
	if err != nil || got != (Interval{3, 7}) {
		t.Fatalf("Parse = %v, %v, want {3 7}, nil", got, err)
	}
}
