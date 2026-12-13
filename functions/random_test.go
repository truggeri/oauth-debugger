package oauthdebugger

import (
	"strings"
	"testing"
)

func TestRandomString(t *testing.T) {
	for _, n := range []int{0, 1, 16, 32, 100} {
		s := RandomString(n)
		if len(s) != n {
			t.Fatalf("RandomString(%d) returned length %d", n, len(s))
		}
		for _, c := range s {
			if !strings.ContainsRune(letterBytes, c) {
				t.Fatalf("RandomString(%d) returned unexpected rune %q", n, c)
			}
		}
	}

	seen := make(map[string]bool)
	for i := 0; i < 1000; i++ {
		s := RandomString(32)
		if seen[s] {
			t.Fatalf("RandomString(32) repeated value %q", s)
		}
		seen[s] = true
	}
}
