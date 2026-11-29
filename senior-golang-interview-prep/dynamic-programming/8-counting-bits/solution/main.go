package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func topDown(n int, cached bool) []int {
	var memo map[int]int
	if cached {
		memo = make(map[int]int)
	}
	var count func(int) int
	count = func(x int) int {
		if x == 0 {
			return 0
		}
		if v, ok := memo[x]; ok {
			return v
		}
		v := count(x>>1) + (x & 1)
		if cached {
			memo[x] = v
		}
		return v
	}
	out := make([]int, n+1)
	for i := range out {
		out[i] = count(i)
	}
	return out
}
func solveRecursive(n int) []int { return topDown(n, false) }
func solveMemo(n int) []int      { return topDown(n, true) }
func solveTabulated(n int) []int {
	out := make([]int, n+1)
	for i := 1; i <= n; i++ {
		out[i] = out[i>>1] + (i & 1)
	}
	return out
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
	fmt.Printf("Recursive: %v\n", solveRecursive(0))
	fmt.Printf("Memo: %v\n", solveMemo(0))
	fmt.Printf("Tabulated: %v\n", solveTabulated(0))
}
