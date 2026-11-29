package main

import "testing"

func burstFirstOracle(nums []int) int {
	best := 0
	for i, x := range nums {
		left, right := 1, 1
		if i > 0 {
			left = nums[i-1]
		}
		if i+1 < len(nums) {
			right = nums[i+1]
		}
		remaining := make([]int, 0, len(nums)-1)
		remaining = append(remaining, nums[:i]...)
		remaining = append(remaining, nums[i+1:]...)
		value := left*x*right + burstFirstOracle(remaining)
		if value > best {
			best = value
		}
	}
	return best
}
func TestAllSmallBurstOrders(t *testing.T) {
	for n := 0; n <= 5; n++ {
		combinations := 1
		for i := 0; i < n; i++ {
			combinations *= 3
		}
		for encoded := 0; encoded < combinations; encoded++ {
			nums := make([]int, n)
			value := encoded
			for i := range nums {
				nums[i] = value % 3
				value /= 3
			}
			want := burstFirstOracle(nums)
			for _, fn := range []func([]int) int{solveRecursive, solveMemo, solveTabulated} {
				if got := fn(nums); got != want {
					t.Fatalf("nums=%v: got %d, want %d", nums, got, want)
				}
			}
		}
	}
}
