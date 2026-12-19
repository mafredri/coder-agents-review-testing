package mathx

import "testing"

func TestAbsPositive(t *testing.T) {
	if got := Abs(3); got != 3 {
		t.Fatalf("Abs(3) = %d, want 3", got)
	}
}

func TestAbsNegative(t *testing.T) {
	if got := Abs(-3); got != 3 {
		t.Fatalf("Abs(-3) = %d, want 3", got)
	}
}
