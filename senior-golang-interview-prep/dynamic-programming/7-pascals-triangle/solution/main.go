package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func topDown(rows int, cached bool) [][]int {
	var memo map[[2]int]int
	if cached {
		memo = make(map[[2]int]int)
	}
	var value func(int, int) int
	value = func(r, c int) int {
		if c == 0 || c == r {
			return 1
		}
		key := [2]int{r, c}
		if v, ok := memo[key]; ok {
			return v
		}
		v := value(r-1, c-1) + value(r-1, c)
		if cached {
			memo[key] = v
		}
		return v
	}
	result := make([][]int, rows)
	for r := range result {
		result[r] = make([]int, r+1)
		for c := range result[r] {
			result[r][c] = value(r, c)
		}
	}
	return result
}
func solveRecursive(rows int) [][]int { return topDown(rows, false) }
func solveMemo(rows int) [][]int      { return topDown(rows, true) }
func solveTabulated(rows int) [][]int {
	result := make([][]int, rows)
	for r := range result {
		result[r] = make([]int, r+1)
		result[r][0], result[r][r] = 1, 1
		for c := 1; c < r; c++ {
			result[r][c] = result[r-1][c-1] + result[r-1][c]
		}
	}
	return result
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
	fmt.Printf("Recursive: %v\n", solveRecursive(1))
	fmt.Printf("Memo: %v\n", solveMemo(1))
	fmt.Printf("Tabulated: %v\n", solveTabulated(1))
}
