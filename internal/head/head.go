package head

// First returns the first n elements as an independent slice.
// The returned slice does not share its backing array with s, so mutating it
// never affects the source slice.
func First(s []int, n int) []int {
	if n < 0 {
		n = 0
	}
	if n > len(s) {
		n = len(s)
	}
	out := make([]int, n)
	copy(out, s[:n])
	return out
}
