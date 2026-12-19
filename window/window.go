// Package window computes moving averages over a fixed-size window.
package window

// Avg keeps the last Size values and their average.
type Avg struct {
	Size   int
	values []float64
	sum    float64
}

// Add records v and returns the average of the last Size values.
func (a *Avg) Add(v float64) float64 {
	a.values = append(a.values, v)
	a.sum += v
	if len(a.values) > a.Size {
		a.sum -= a.values[0]
		a.values = a.values[1:]
	}
	return a.sum / float64(len(a.values))
}

// Max returns the largest value in the window.
func (a *Avg) Max() float64 {
	m := 0.0
	for _, v := range a.values {
		if v > m {
			m = v
		}
	}
	return m
}
