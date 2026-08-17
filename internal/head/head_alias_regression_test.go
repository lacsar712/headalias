package head_test

import (
	"testing"

	"example.com/headalias/internal/head"
)

// TestHeadAliasNoMutation is a regression test for the slice aliasing bug:
// mutating the slice returned by First must never mutate the source slice,
// because the contract requires the result to be independent.
func TestHeadAliasNoMutation(t *testing.T) {
	src := []int{1, 2, 3, 4, 5}

	// Full-range prefix: every element of the result is written.
	h := head.First(src, len(src))
	for i := range h {
		h[i] = -1
	}
	for i, v := range src {
		if v != i+1 {
			t.Fatalf("source mutated at index %d: got %d, want %d (src=%v)", i, v, i+1, src)
		}
	}

	// Partial prefix: write outside the logical range must still not touch src.
	h2 := head.First(src, 2)
	h2[0], h2[1] = 100, 200
	if src[0] != 1 || src[1] != 2 {
		t.Fatalf("source mutated by partial prefix: %v", src)
	}
}

func TestFirstBoundaries(t *testing.T) {
	src := []int{1, 2, 3, 4}

	// n greater than length clamps to length and still returns an independent copy.
	h := head.First(src, 100)
	if len(h) != len(src) {
		t.Fatalf("n>len: got len %d, want %d", len(h), len(src))
	}
	for i := range h {
		h[i] = 0
	}
	for i, v := range src {
		if v != i+1 {
			t.Fatalf("n>len source mutated: %v", src)
		}
	}

	// n == 0 returns a non-nil-or-nil but definitely unaliased slice.
	h0 := head.First(src, 0)
	if len(h0) != 0 {
		t.Fatalf("n==0: got len %d, want 0", len(h0))
	}

	// Negative n is treated as empty.
	hn := head.First(src, -3)
	if len(hn) != 0 {
		t.Fatalf("n<0: got len %d, want 0", len(hn))
	}
}
