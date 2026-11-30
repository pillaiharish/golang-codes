package main

import (
	"fmt"
	"reflect"
	"testing"
)

func TestVariants(t *testing.T) {
	cases := []struct {
		k      int
		prices []int
		want   int
	}{
		{1, []int{1, 4, 2, 7}, 6},
		{2, []int{1, 4, 2, 7}, 8},
		{0, []int{1, 3}, 0},
		{100, []int{1, 2, 1, 2}, 2},
		{2, []int{3, 2, 6, 5, 0, 3}, 7},
		{2, []int{}, 0},
	}
	variants := map[string]func(int, []int) int{
		"Recursive": solveRecursive,
		"Memo":      solveMemo,
		"Tabulated": solveTabulated,
		"Optimized": solveOptimized,
	}
	for name, solve := range variants {
		for i, tc := range cases {
			t.Run(fmt.Sprintf("%s/case_%d", name, i), func(t *testing.T) {
				before := fmt.Sprintf("%#v", tc)
				got := solve(tc.k, tc.prices)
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
