package main

import (
	"fmt"
	"reflect"
	"testing"
)

func TestVariants(t *testing.T) {
	cases := []struct {
		stones []int
		want   int
	}{
		{[]int{1, 2, 4}, 1},
		{[]int{2, 7, 4, 1, 8, 1}, 1},
		{[]int{3, 3}, 0},
		{[]int{7}, 7},
		{[]int{31, 26, 33, 21, 40}, 5},
	}
	variants := map[string]func([]int) int{
		"Recursive": solveRecursive,
		"Memo":      solveMemo,
		"Tabulated": solveTabulated,
		"Optimized": solveOptimized,
	}
	for name, solve := range variants {
		for i, tc := range cases {
			t.Run(fmt.Sprintf("%s/case_%d", name, i), func(t *testing.T) {
				before := fmt.Sprintf("%#v", tc)
				got := solve(tc.stones)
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
