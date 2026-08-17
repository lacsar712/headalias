package head

// First returns the first n elements.
func First(s []int, n int) []int {
	if n > len(s) {
		n = len(s)
	}
	return s[:n]
}
