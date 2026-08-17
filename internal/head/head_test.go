package head_test

import (
	"testing"
	"example.com/headalias/internal/head"
)

func TestFirstIndependent(t *testing.T) {
	src := []int{1, 2, 3, 4}
	h := head.First(src, 2)
	h[0] = 99
	if src[0] != 1 {
		t.Fatalf("source mutated: %v", src)
	}
}
