package main

import (
	"fmt"
	"reflect"
	"testing"
)

func TestVariants(t *testing.T) {
	cases := []struct {
		s    string
		p    string
		want bool
	}{
		{"abc", "a?*", true},
		{"", "*", true},
		{"aa", "a", false},
		{"adceb", "*a*b", true},
		{"acdcb", "a*c?b", false},
		{"", "?", false},
		{"ab", "**", true},
		{"", "", true},
	}
	variants := map[string]func(string, string) bool{
		"Recursive": solveRecursive,
		"Memo":      solveMemo,
		"Tabulated": solveTabulated,
		"Optimized": solveOptimized,
	}
	for name, solve := range variants {
		for i, tc := range cases {
			t.Run(fmt.Sprintf("%s/case_%d", name, i), func(t *testing.T) {
				before := fmt.Sprintf("%#v", tc)
				got := solve(tc.s, tc.p)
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
