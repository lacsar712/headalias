package head

// First returns the first n elements as an independent copy.
func First(s []int, n int) []int {
	if n > len(s) {
		n = len(s)
	}
	out := make([]int, n)
	copy(out, s[:n])
	return out
}
