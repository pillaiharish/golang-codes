package main

import "testing"

func wordsThrough(alphabet []string, limit int) []string {
	all, layer := []string{""}, []string{""}
	for length := 1; length <= limit; length++ {
		next := []string{}
		for _, prefix := range layer {
			for _, letter := range alphabet {
				next = append(next, prefix+letter)
			}
		}
		all = append(all, next...)
		layer = next
	}
	return all
}

func cutOracle(s string) int {
	if len(s) == 0 {
		return 0
	}
	best := len(s) - 1
	for mask := 0; mask < (1 << (len(s) - 1)); mask++ {
		start, cuts, valid := 0, 0, true
		for end := 1; end <= len(s); end++ {
			if end < len(s) && mask&(1<<(end-1)) == 0 {
				continue
			}
			for l, r := start, end-1; l < r; l, r = l+1, r-1 {
				if s[l] != s[r] {
					valid = false
				}
			}
			if end < len(s) {
				cuts++
			}
			start = end
		}
		if valid && cuts < best {
			best = cuts
		}
	}
	return best
}
func TestAllSmallPartitions(t *testing.T) {
	for _, s := range wordsThrough([]string{"a", "b"}, 8) {
		want := cutOracle(s)
		for _, fn := range []func(string) int{solveRecursive, solveMemo, solveTabulated, solveOptimized} {
			if got := fn(s); got != want {
				t.Fatalf("s=%q: got %d, want %d", s, got, want)
			}
		}
	}
}
