package main

import (
	"regexp"
	"testing"
)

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

func TestAgainstStandardRegexp(t *testing.T) {
	texts := wordsThrough([]string{"a", "b"}, 3)
	patterns := wordsThrough([]string{"a", "b", ".", "a*", "b*", ".*"}, 3)
	for _, p := range patterns {
		reference := regexp.MustCompile("^(?:" + p + ")$")
		for _, s := range texts {
			want := reference.MatchString(s)
			for _, fn := range []func(string, string) bool{solveRecursive, solveMemo, solveTabulated, solveOptimized} {
				if got := fn(s, p); got != want {
					t.Fatalf("text=%q pattern=%q: got %v, want %v", s, p, got, want)
				}
			}
		}
	}
}
