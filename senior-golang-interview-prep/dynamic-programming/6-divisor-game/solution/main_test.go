package main

import (
	"fmt"
	"reflect"
	"testing"
)

func TestVariants(t *testing.T) {
	cases := []struct {
		n    int
		want bool
	}{
		{1, false},
		{2, true},
		{3, false},
		{4, true},
		{9, false},
	}
	variants := map[string]func(int) bool{
		"Recursive": solveRecursive,
		"Memo":      solveMemo,
		"Tabulated": solveTabulated,
		"Optimized": solveOptimized,
	}
	for name, solve := range variants {
		for i, tc := range cases {
			t.Run(fmt.Sprintf("%s/case_%d", name, i), func(t *testing.T) {
				before := fmt.Sprintf("%#v", tc)
				got := solve(tc.n)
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
