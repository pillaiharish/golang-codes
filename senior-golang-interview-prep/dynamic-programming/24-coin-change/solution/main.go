package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func topDown(coins []int, amount int, cached bool) int {
	inf := amount + 1
	var memo map[int]int
	if cached {
		memo = make(map[int]int)
	}
	var visit func(int) int
	visit = func(a int) int {
		if a == 0 {
			return 0
		}
		if v, ok := memo[a]; ok {
			return v
		}
		best := inf
		for _, c := range coins {
			if c <= a {
				previous := visit(a - c)
				if previous != inf {
					best = minInt(best, previous+1)
				}
			}
		}
		if cached {
			memo[a] = best
		}
		return best
	}
	answer := visit(amount)
	if answer == inf {
		return -1
	}
	return answer
}
func solveRecursive(coins []int, amount int) int { return topDown(coins, amount, false) }
func solveMemo(coins []int, amount int) int      { return topDown(coins, amount, true) }
func solveTabulated(coins []int, amount int) int {
	inf := amount + 1
	dp := make([]int, amount+1)
	for a := 1; a <= amount; a++ {
		dp[a] = inf
		for _, c := range coins {
			if c <= a && dp[a-c] != inf {
				dp[a] = minInt(dp[a], dp[a-c]+1)
			}
		}
	}
	if dp[amount] == inf {
		return -1
	}
	return dp[amount]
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
	fmt.Printf("Recursive: %v\n", solveRecursive([]int{1, 3, 4}, 6))
	fmt.Printf("Memo: %v\n", solveMemo([]int{1, 3, 4}, 6))
	fmt.Printf("Tabulated: %v\n", solveTabulated([]int{1, 3, 4}, 6))
}
