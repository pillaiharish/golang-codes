package main

import (
	"fmt"
	"reflect"
	"testing"
)

func TestVariants(t *testing.T) {
	cases := []struct {
		strs []string
		m    int
		n    int
		want int
	}{
		{[]string{"0", "1", "01"}, 1, 1, 2},
		{[]string{"10", "0001", "111001", "1", "0"}, 5, 3, 4},
		{[]string{"0"}, 0, 0, 0},
		{[]string{"0", "0", "1"}, 2, 0, 2},
	}
	variants := map[string]func([]string, int, int) int{
		"Recursive": solveRecursive,
		"Memo":      solveMemo,
		"Tabulated": solveTabulated,
		"Optimized": solveOptimized,
	}
	for name, solve := range variants {
		for i, tc := range cases {
			t.Run(fmt.Sprintf("%s/case_%d", name, i), func(t *testing.T) {
				before := fmt.Sprintf("%#v", tc)
				got := solve(tc.strs, tc.m, tc.n)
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
