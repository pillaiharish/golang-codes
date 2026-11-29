package main

import (
	"fmt"
	"reflect"
	"testing"
)

func TestVariants(t *testing.T) {
	cases := []struct {
		grid [][]int
		want int
	}{
		{[][]int{{1, 2}, {3, 4}}, 7},
		{[][]int{{0}}, 0},
		{[][]int{{1, 2, 3}}, 6},
		{[][]int{{1}, {2}, {3}}, 6},
		{[][]int{{1, 3, 1}, {1, 5, 1}, {4, 2, 1}}, 7},
	}
	variants := map[string]func([][]int) int{
		"Recursive": solveRecursive,
		"Memo":      solveMemo,
		"Tabulated": solveTabulated,
		"Optimized": solveOptimized,
	}
	for name, solve := range variants {
		for i, tc := range cases {
			t.Run(fmt.Sprintf("%s/case_%d", name, i), func(t *testing.T) {
				before := fmt.Sprintf("%#v", tc)
				got := solve(tc.grid)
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
