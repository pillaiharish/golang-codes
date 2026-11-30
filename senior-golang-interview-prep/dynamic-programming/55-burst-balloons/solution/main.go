package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func padded(nums []int) []int {
	a := make([]int, len(nums)+2)
	a[0], a[len(a)-1] = 1, 1
	copy(a[1:], nums)
	return a
}
func topDown(nums []int, cached bool) int {
	a := padded(nums)
	var memo map[[2]int]int
	if cached {
		memo = make(map[[2]int]int)
	}
	var visit func(int, int) int
	visit = func(l, r int) int {
		if r-l < 2 {
			return 0
		}
		key := [2]int{l, r}
		if v, ok := memo[key]; ok {
			return v
		}
		best := 0
		for k := l + 1; k < r; k++ {
			best = maxInt(best, visit(l, k)+a[l]*a[k]*a[r]+visit(k, r))
		}
		if cached {
			memo[key] = best
		}
		return best
	}
	return visit(0, len(a)-1)
}
func solveRecursive(nums []int) int { return topDown(nums, false) }
func solveMemo(nums []int) int      { return topDown(nums, true) }
func solveTabulated(nums []int) int {
	a := padded(nums)
	n := len(a)
	dp := make([][]int, n)
	for i := range dp {
		dp[i] = make([]int, n)
	}
	for gap := 2; gap < n; gap++ {
		for l := 0; l+gap < n; l++ {
			r := l + gap
			for k := l + 1; k < r; k++ {
				dp[l][r] = maxInt(dp[l][r], dp[l][k]+a[l]*a[k]*a[r]+dp[k][r])
			}
		}
	}
	return dp[0][n-1]
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func main() {
	fmt.Printf("Recursive: %v\n", solveRecursive([]int{2, 3}))
	fmt.Printf("Memo: %v\n", solveMemo([]int{2, 3}))
	fmt.Printf("Tabulated: %v\n", solveTabulated([]int{2, 3}))
}
