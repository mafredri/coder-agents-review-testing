package stack

import "testing"

func TestPushPop(t *testing.T) {
	var s Stack
	s.Push("a")
	s.Push("b")
	if v, ok := s.Pop(); !ok || v != "b" {
		t.Fatalf("Pop = %q, %v", v, ok)
	}
}
