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
		{[]int{0, 1}, 1, 2},
		{[]int{1, 1, 1, 1, 1}, 3, 5},
		{[]int{1}, -1, 1},
		{[]int{1}, 2, 0},
		{[]int{0, 0}, 0, 4},
		{[]int{1, 2}, 0, 0},
		{[]int{1}, 1, 1},
		{[]int{1, 0}, 1, 2}, // A trailing zero still has two sign choices.
		{[]int{1, 0, 0}, 1, 4},
		{[]int{0}, 0, 2},
		{[]int{0}, 1, 0},
		{[]int{1}, -2, 0},         // Negative target outside the reachable range.
		{[]int{1, 1}, 1, 0},       // In range, but total+target is odd.
		{[]int{1, 2, 5}, 0, 0},    // Valid transformed target, no matching subset.
		{[]int{1, 1}, 0, 2},       // Count two labeled sign assignments.
		{[]int{0, 0, 1}, -1, 4},   // P=0; zeros still multiply the count.
		{[]int{2, 2, 3, 5}, 0, 0}, // A forward loop would illegally reuse an item.
		{[]int{1, 2, 3}, -6, 1},
		{[]int{1, 2, 3}, 6, 1},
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

// Independently enumerate plus/minus assignments, without using the subset
// transformation or take/skip recurrence implemented by the solutions.
func TestVariantsAgainstSignEnumeration(t *testing.T) {
	variants := map[string]func([]int, int) int{
		"Recursive": solveRecursive,
		"Memo":      solveMemo,
		"Tabulated": solveTabulated,
		"Optimized": solveOptimized,
	}
	for n := 1; n <= 6; n++ {
		arrays := 1
		for i := 0; i < n; i++ {
			arrays *= 4
		}
		for encoded := 0; encoded < arrays; encoded++ {
			nums := make([]int, n)
			value, total := encoded, 0
			for i := range nums {
				nums[i] = value % 4
				value /= 4
				total += nums[i]
			}
			counts := make(map[int]int)
			for mask := 0; mask < 1<<n; mask++ {
				sum := 0
				for i, num := range nums {
					if mask&(1<<i) != 0 {
						sum += num
					} else {
						sum -= num
					}
				}
				counts[sum]++
			}
			for target := -total - 1; target <= total+1; target++ {
				for name, solve := range variants {
					if got := solve(nums, target); got != counts[target] {
						t.Fatalf("%s(%v, %d) = %d, want %d", name, nums, target, got, counts[target])
					}
				}
			}
		}
	}
}

func TestTwentyZeros(t *testing.T) {
	nums := make([]int, 20)
	for name, solve := range map[string]func([]int, int) int{
		"Memo":      solveMemo,
		"Tabulated": solveTabulated,
		"Optimized": solveOptimized,
	} {
		if got := solve(nums, 0); got != 1<<20 {
			t.Fatalf("%s: got %d, want %d", name, got, 1<<20)
		}
	}
}
