package main

import (
	"fmt"
	"reflect"
	"testing"
)

func TestVariants(t *testing.T) {
	cases := []struct {
		prices []int
		fee    int
		want   int
	}{
		{[]int{1, 4, 2, 7}, 2, 4},
		{[]int{1, 3, 2, 8, 4, 9}, 2, 8},
		{[]int{5}, 2, 0},
		{[]int{1, 2}, 5, 0},
		{[]int{}, 2, 0},
	}
	variants := map[string]func([]int, int) int{
		"Recursive": solveRecursive,
		"Memo":      solveMemo,
		"Tabulated": solveTabulated,
		"Optimized": solveOptimized,
	}
	for name, solve := range variants {
		for i, tc := range cases {
			t.Run(fmt.Sprintf("%s/case_%d", name, i), func(t *testing.T) {
				before := fmt.Sprintf("%#v", tc)
				got := solve(tc.prices, tc.fee)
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
