package paginate

import (
	"slices"
	"testing"
)

func TestPages(t *testing.T) {
	if got := Pages(20, 10); got != 2 {
		t.Fatalf("Pages(20, 10) = %d, want 2", got)
	}
}

func TestPage(t *testing.T) {
	items := []int{1, 2, 3, 4, 5, 6}
	if got := Page(items, 2, 3); !slices.Equal(got, []int{4, 5, 6}) {
		t.Fatalf("Page(items, 2, 3) = %v", got)
	}
	if got := Page(items, 3, 3); got != nil {
		t.Fatalf("Page(items, 3, 3) = %v, want nil", got)
	}
}

func TestWindow(t *testing.T) {
	if got := Window(5, 20, 4); !slices.Equal(got, []int{3, 4, 5, 6}) {
		t.Fatalf("Window(5, 20, 4) = %v", got)
	}
}
