package clamp

import "testing"

func TestIntBelow(t *testing.T) {
	if got := Int(-5, 0, 10); got != 0 {
		t.Fatalf("Int = %d, want 0", got)
	}
}

func TestPercent(t *testing.T) {
	if got := Percent(1, 4); got != 25 {
		t.Fatalf("Percent = %d, want 25", got)
	}
}
