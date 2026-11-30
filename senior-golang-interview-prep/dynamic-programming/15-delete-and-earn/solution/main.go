package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func points(nums []int) []int {
	largest := 0
	for _, x := range nums {
		largest = maxInt(largest, x)
	}
	out := make([]int, largest+1)
	for _, x := range nums {
		out[x] += x
	}
	return out
}
func topDown(nums []int, cached bool) int {
	p := points(nums)
	var memo map[int]int
	if cached {
		memo = make(map[int]int)
	}
	var visit func(int) int
	visit = func(v int) int {
		if v >= len(p) {
			return 0
		}
		if a, ok := memo[v]; ok {
			return a
		}
		a := maxInt(visit(v+1), p[v]+visit(v+2))
		if cached {
			memo[v] = a
		}
		return a
	}
	return visit(0)
}
func solveRecursive(nums []int) int { return topDown(nums, false) }
func solveMemo(nums []int) int      { return topDown(nums, true) }
func solveTabulated(nums []int) int {
	p := points(nums)
	dp := make([]int, len(p)+2)
	for v := len(p) - 1; v >= 0; v-- {
		dp[v] = maxInt(dp[v+1], p[v]+dp[v+2])
	}
	return dp[0]
}
func solveOptimized(nums []int) int {
	p := points(nums)
	a, b := 0, 0
	for _, v := range p {
		a, b = b, maxInt(b, a+v)
	}
	return b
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
	fmt.Printf("Recursive: %v\n", solveRecursive([]int{2, 2, 3, 3, 3, 4}))
	fmt.Printf("Memo: %v\n", solveMemo([]int{2, 2, 3, 3, 3, 4}))
	fmt.Printf("Tabulated: %v\n", solveTabulated([]int{2, 2, 3, 3, 3, 4}))
	fmt.Printf("Optimized: %v\n", solveOptimized([]int{2, 2, 3, 3, 3, 4}))
}
