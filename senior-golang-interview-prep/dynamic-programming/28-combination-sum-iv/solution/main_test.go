package main

import (
	"fmt"
	"reflect"
	"testing"
)

func TestVariants(t *testing.T) {
	cases := []struct {
		nums   []int
		target int
		want   int
	}{
		{[]int{1, 2}, 3, 3},
		{[]int{1, 2, 3}, 4, 7},
		{[]int{2}, 3, 0},
		{[]int{2}, 0, 1},
	}
	variants := map[string]func([]int, int) int{
		"Recursive": solveRecursive,
		"Memo":      solveMemo,
		"Tabulated": solveTabulated,
	}
	for name, solve := range variants {
		for i, tc := range cases {
			t.Run(fmt.Sprintf("%s/case_%d", name, i), func(t *testing.T) {
				before := fmt.Sprintf("%#v", tc)
				got := solve(tc.nums, tc.target)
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

func TestLargeUnreachable(t *testing.T) {
	nums := []int{2, 4, 6}
	if got := solveTabulated(nums, 199); got != 0 {
		t.Fatalf("odd target: %d", got)
	}
	if got := solveMemo(nums, 199); got != 0 {
		t.Fatalf("memo odd target: %d", got)
	}
}
