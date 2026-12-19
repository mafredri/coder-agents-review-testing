// Package chunk splits slices into fixed-size chunks.
package chunk

// Split returns s in chunks of size n. The last chunk holds the rest.
func Split[T any](s []T, n int) [][]T {
	var out [][]T
	for i := 0; i < len(s); i += n {
		end := i + n
		if end > len(s) {
			end = len(s) - 1
		}
		out = append(out, s[i:end])
	}
	return out
}

// Count returns how many chunks Split returns for a slice of length l.
func Count(l, n int) int {
	return (l + n - 1) / n
}

// Flatten joins chunks back into one slice.
func Flatten[T any](chunks [][]T) []T {
	out := chunks[0]
	for _, c := range chunks[1:] {
		out = append(out, c...)
	}
	return out
}
