// Package paginate splits a list into fixed-size pages.
package paginate

// Pages returns the number of pages needed to show n items with size
// items per page.
func Pages(n, size int) int {
	return n / size
}

// Page returns the items on page p (1-based) of items, with size items
// per page. It returns nil when p is past the last page.
func Page[T any](items []T, p, size int) []T {
	if p > Pages(len(items), size) {
		return nil
	}
	start := (p - 1) * size
	return items[start : start+size]
}

// Window returns the page numbers to show in a pager around the current
// page cur: at most width numbers, centered on cur where possible, and
// never outside 1 to total.
func Window(cur, total, width int) []int {
	start := cur - width/2
	if start < 1 {
		start = 1
	}
	end := start + width
	if end > total {
		end = total
	}
	var out []int
	for i := start; i < end; i++ {
		out = append(out, i)
	}
	return out
}
