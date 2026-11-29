package main

import (
	"fmt"
	"reflect"
	"testing"
)

func TestVariants(t *testing.T) {
	cases := []struct {
		s    string
		want string
	}{
		{"cbbd", "bb"},
		{"a", "a"},
		{"abba", "abba"},
		{"abc", "a"},
		{"", ""},
	}
	variants := map[string]func(string) string{
		"Recursive": solveRecursive,
		"Memo":      solveMemo,
		"Tabulated": solveTabulated,
		"Optimized": solveOptimized,
	}
	for name, solve := range variants {
		for i, tc := range cases {
			t.Run(fmt.Sprintf("%s/case_%d", name, i), func(t *testing.T) {
				before := fmt.Sprintf("%#v", tc)
				got := solve(tc.s)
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

func TestTies(t *testing.T) {
	for _, fn := range []func(string) string{solveRecursive, solveMemo, solveTabulated, solveOptimized} {
		got := fn("babad")
		if got != "bab" && got != "aba" {
			t.Fatalf("invalid longest tie: %q", got)
		}
	}
}
