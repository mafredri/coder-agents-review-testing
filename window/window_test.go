package window

import "testing"

func TestAddBelowSize(t *testing.T) {
	a := &Avg{Size: 3}
	a.Add(1)
	if got := a.Add(3); got != 2 {
		t.Fatalf("Add = %v, want 2", got)
	}
}

func TestMax(t *testing.T) {
	a := &Avg{Size: 3}
	a.Add(1)
	a.Add(5)
	if got := a.Max(); got != 5 {
		t.Fatalf("Max = %v, want 5", got)
	}
}
