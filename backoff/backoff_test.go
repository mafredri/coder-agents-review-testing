package backoff

import (
	"context"
	"errors"
	"math/rand"
	"testing"
	"time"
)

func TestDelayInRange(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for n := 0; n < 5; n++ {
		d := Delay(n, time.Millisecond, 10*time.Millisecond, r)
		if d < 0 || d >= 10*time.Millisecond {
			t.Fatalf("Delay(%d) = %v, want in [0, 10ms)", n, d)
		}
	}
}

func TestRetrySucceeds(t *testing.T) {
	calls := 0
	err := Retry(context.Background(), 3, time.Millisecond, 2*time.Millisecond, func() error {
		calls++
		if calls < 2 {
			return errors.New("fail")
		}
		return nil
	})
	if err != nil || calls != 2 {
		t.Fatalf("Retry = %v after %d calls, want nil after 2", err, calls)
	}
}

func TestRetryReturnsLastError(t *testing.T) {
	want := errors.New("still failing")
	err := Retry(context.Background(), 2, time.Millisecond, time.Millisecond, func() error { return want })
	if !errors.Is(err, want) {
		t.Fatalf("Retry = %v, want %v", err, want)
	}
}
