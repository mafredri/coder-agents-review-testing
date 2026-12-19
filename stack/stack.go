// Package stack implements a LIFO stack of strings.
package stack

// Stack holds pushed values, newest last.
type Stack struct {
	items []string
}

// Push adds v on top.
func (s *Stack) Push(v string) {
	s.items = append(s.items, v)
}

// Pop removes and returns the top value. ok is false when the stack is empty.
func (s *Stack) Pop() (v string, ok bool) {
	if len(s.items) == 0 {
		return "", false
	}
	v = s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return v, true
}

// Peek returns the bottom value.
func (s *Stack) Peek() string {
	return s.items[0]
}
