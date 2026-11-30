package main

import (
	"fmt"
	"reflect"
	"testing"
)

func TestVariants(t *testing.T) {
	cases := []struct {
		s    string
		t    string
		want int
	}{
		{"aaaa", "aa", 6},
		{"rabbbit", "rabbit", 3},
		{"babgbag", "bag", 5},
		{"abc", "", 1},
		{"", "a", 0},
		{"a", "aa", 0},
	}
	variants := map[string]func(string, string) int{
		"Recursive": solveRecursive,
		"Memo":      solveMemo,
		"Tabulated": solveTabulated,
		"Optimized": solveOptimized,
	}
	for name, solve := range variants {
		for i, tc := range cases {
			t.Run(fmt.Sprintf("%s/case_%d", name, i), func(t *testing.T) {
				before := fmt.Sprintf("%#v", tc)
				got := solve(tc.s, tc.t)
				if !reflect.DeepEqual(got, tc.want) {
					t.Fatalf("got %v, want %v", got, tc.want)
				}
				if after := fmt.Sprintf("%#v", tc); after != before {
					t.Fatal("solution mutated its input")
				}
			})
		}
	}
}

func TestHugePrefixButNoFullMatch(t *testing.T) {
	s, target := "", ""
	for i := 0; i < 100; i++ {
		s += "a"
	}
	for i := 0; i < 50; i++ {
		target += "a"
	}
	target += "b"
	for _, fn := range []func(string, string) int{solveMemo, solveTabulated, solveOptimized} {
		if got := fn(s, target); got != 0 {
			t.Fatalf("got %d", got)
		}
	}
}
