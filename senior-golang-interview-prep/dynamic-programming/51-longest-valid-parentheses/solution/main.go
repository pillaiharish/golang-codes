package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func topDown(s string, cached bool) int {
	var memo map[int]int
	if cached {
		memo = make(map[int]int)
	}
	var ending func(int) int
	ending = func(i int) int {
		if i < 0 || s[i] == '(' {
			return 0
		}
		if v, ok := memo[i]; ok {
			return v
		}
		previous := ending(i - 1)
		opening := i - previous - 1
		v := 0
		if opening >= 0 && s[opening] == '(' {
			v = previous + 2 + ending(opening-1)
		}
		if cached {
			memo[i] = v
		}
		return v
	}
	best := 0
	for i := range s {
		best = maxInt(best, ending(i))
	}
	return best
}
func solveRecursive(s string) int { return topDown(s, false) }
func solveMemo(s string) int      { return topDown(s, true) }
func solveTabulated(s string) int {
	dp := make([]int, len(s))
	best := 0
	for i := 0; i < len(s); i++ {
		if s[i] != ')' {
			continue
		}
		previous := 0
		if i > 0 {
			previous = dp[i-1]
		}
		opening := i - previous - 1
		if opening >= 0 && s[opening] == '(' {
			dp[i] = previous + 2
			if opening > 0 {
				dp[i] += dp[opening-1]
			}
			best = maxInt(best, dp[i])
		}
	}
	return best
}
func solveOptimized(s string) int {
	best, left, right := 0, 0, 0
	for i := 0; i < len(s); i++ {
		if s[i] == '(' {
			left++
		} else {
			right++
		}
		if left == right {
			best = maxInt(best, left+right)
		} else if right > left {
			left, right = 0, 0
		}
	}
	left, right = 0, 0
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == '(' {
			left++
		} else {
			right++
		}
		if left == right {
			best = maxInt(best, left+right)
		} else if left > right {
			left, right = 0, 0
		}
	}
	return best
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
	fmt.Printf("Recursive: %v\n", solveRecursive("()(())"))
	fmt.Printf("Memo: %v\n", solveMemo("()(())"))
	fmt.Printf("Tabulated: %v\n", solveTabulated("()(())"))
	fmt.Printf("Optimized: %v\n", solveOptimized("()(())"))
}
