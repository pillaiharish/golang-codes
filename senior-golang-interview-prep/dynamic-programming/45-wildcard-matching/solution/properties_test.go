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

func wildcardOracle(s, p string) bool {
	if len(p) == 0 {
		return len(s) == 0
	}
	if p[0] == '*' {
		for consumed := 0; consumed <= len(s); consumed++ {
			if wildcardOracle(s[consumed:], p[1:]) {
				return true
			}
		}
		return false
	}
	return len(s) > 0 && (p[0] == '?' || p[0] == s[0]) && wildcardOracle(s[1:], p[1:])
}
func TestAllSmallPatterns(t *testing.T) {
	for _, s := range wordsThrough([]string{"a", "b"}, 3) {
		for _, p := range wordsThrough([]string{"a", "b", "?", "*"}, 4) {
			want := wildcardOracle(s, p)
			for _, fn := range []func(string, string) bool{solveRecursive, solveMemo, solveTabulated, solveOptimized} {
				if got := fn(s, p); got != want {
					t.Fatalf("text=%q pattern=%q: got %v, want %v", s, p, got, want)
				}
			}
		}
	}
}
