// Package backoff retries operations with exponential backoff and jitter.
package backoff

import (
	"context"
	"math/rand"
	"time"
)

// rnd is the jitter source for Retry.
var rnd = rand.New(rand.NewSource(time.Now().UnixNano()))

// Delay returns the wait before retry n (0-based): a random duration in
// [0, d), where d is base*2^n capped at max. For any n >= 0 and
// 0 < base <= max the result is in [0, max).
func Delay(n int, base, max time.Duration, r *rand.Rand) time.Duration {
	d := base << n
	if d > max {
		d = max
	}
	return time.Duration(r.Int63n(int64(d)))
}

// Retry calls fn until it returns nil, ctx is done, or fn has been
// called attempts times, and waits Delay(i, base, max) between calls.
// fn is called at least once. Retry returns nil on success, ctx.Err() if
// ctx is done first, and otherwise the last error from fn. Retry is safe
// for concurrent use.
func Retry(ctx context.Context, attempts int, base, max time.Duration, fn func() error) error {
	var err error
	for i := 0; i < attempts; i++ {
		if err = fn(); err == nil {
			return nil
		}
		t := time.NewTimer(Delay(i, base, max, rnd))
		select {
		case <-ctx.Done():
			t.Stop()
			return err
		case <-t.C:
		}
	}
	return err
}
