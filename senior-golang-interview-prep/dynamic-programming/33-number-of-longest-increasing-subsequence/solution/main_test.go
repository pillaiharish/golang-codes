package main

import (
	"fmt"
	"reflect"
	"testing"
)

func TestVariants(t *testing.T) {
	cases := []struct {
		nums []int
		want int
	}{
		{[]int{1, 3, 2, 4}, 2},
		{[]int{2, 2, 2, 2, 2}, 5},
		{[]int{1, 3, 5, 4, 7}, 2},
		{[]int{1}, 1},
	}
	variants := map[string]func([]int) int{
		"Recursive": solveRecursive,
		"Memo":      solveMemo,
		"Tabulated": solveTabulated,
	}
	for name, solve := range variants {
		for i, tc := range cases {
			t.Run(fmt.Sprintf("%s/case_%d", name, i), func(t *testing.T) {
				before := fmt.Sprintf("%#v", tc)
				got := solve(tc.nums)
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

func TestLargeDiscardedCounts(t *testing.T) {
	nums := []int{}
	for i := 0; i < 65; i++ {
		nums = append(nums, 1000+i, 1000+i)
	}
	for i := 1; i <= 70; i++ {
		nums = append(nums, i)
	}
	for _, fn := range []func([]int) int{solveMemo, solveTabulated} {
		if got := fn(nums); got != 1 {
			t.Fatalf("got %d, want 1", got)
		}
	}
}
