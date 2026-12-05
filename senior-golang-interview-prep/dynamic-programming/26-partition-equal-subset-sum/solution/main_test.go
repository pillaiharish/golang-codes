package main

import (
	"fmt"
	"reflect"
	"testing"
)

func TestVariants(t *testing.T) {
	cases := []struct {
		nums []int
		want bool
	}{
		{[]int{1, 2, 3}, true},
		{[]int{1, 2, 4}, false},
		{[]int{1, 5, 11, 5}, true},
		{[]int{2, 2, 3, 5}, false},
		{[]int{1}, false},
		{[]int{1, 2, 3, 5}, false}, // Odd total.
		{[]int{1, 2, 5}, false},    // Even total, but no subset reaches 4.
		{[]int{2}, false},          // A value larger than the target is skipped.
		{[]int{1, 1}, true},        // Exact hit, including the last item.
		{[]int{2, 2}, true},        // Equal values are separate one-use items.
		{[]int{3, 3, 3, 3}, true},
		{[]int{1, 1, 4}, false},
		{[]int{100, 100}, true},
	}
	variants := map[string]func([]int) bool{
		"Recursive": solveRecursive,
		"Memo":      solveMemo,
		"Tabulated": solveTabulated,
		"Optimized": solveOptimized,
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

// Enumerate subsets independently of the DP recurrence. This catches, among
// other mistakes, reusing an item by scanning the compressed table forward.
func TestVariantsAgainstSubsetEnumeration(t *testing.T) {
	variants := map[string]func([]int) bool{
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
				nums[i] = value%4 + 1
				value /= 4
				total += nums[i]
			}
			want := false
			for mask := 0; mask < 1<<n; mask++ {
				subsetSum := 0
				for i, num := range nums {
					if mask&(1<<i) != 0 {
						subsetSum += num
					}
				}
				if 2*subsetSum == total {
					want = true
					break
				}
			}
			for name, solve := range variants {
				if got := solve(nums); got != want {
					t.Fatalf("%s(%v) = %v, want %v", name, nums, got, want)
				}
			}
		}
	}
}
