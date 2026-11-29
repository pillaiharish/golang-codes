package main

import (
	"fmt"
	"math/big"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

type state struct {
	length int
	count  *big.Int
}

func mergeEnding(answer *state, child state) {
	candidate := child.length + 1
	if candidate > answer.length {
		answer.length = candidate
		answer.count.Set(child.count)
	} else if candidate == answer.length {
		answer.count.Add(answer.count, child.count)
	}
}
func totalLongest(states []state) int {
	best := 0
	count := new(big.Int)
	for _, s := range states {
		if s.length > best {
			best = s.length
			count.Set(s.count)
		} else if s.length == best {
			count.Add(count, s.count)
		}
	}
	return int(count.Int64())
}
func topDown(nums []int, cached bool) int {
	var memo map[int]state
	if cached {
		memo = make(map[int]state)
	}
	var ending func(int) state
	ending = func(i int) state {
		if v, ok := memo[i]; ok {
			return v
		}
		answer := state{1, big.NewInt(1)}
		for j := 0; j < i; j++ {
			if nums[j] < nums[i] {
				mergeEnding(&answer, ending(j))
			}
		}
		if cached {
			memo[i] = answer
		}
		return answer
	}
	states := make([]state, len(nums))
	for i := range nums {
		states[i] = ending(i)
	}
	return totalLongest(states)
}
func solveRecursive(nums []int) int { return topDown(nums, false) }
func solveMemo(nums []int) int      { return topDown(nums, true) }
func solveTabulated(nums []int) int {
	dp := make([]state, len(nums))
	for i := range nums {
		dp[i] = state{1, big.NewInt(1)}
		for j := 0; j < i; j++ {
			if nums[j] < nums[i] {
				mergeEnding(&dp[i], dp[j])
			}
		}
	}
	return totalLongest(dp)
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
	fmt.Printf("Recursive: %v\n", solveRecursive([]int{1, 3, 2, 4}))
	fmt.Printf("Memo: %v\n", solveMemo([]int{1, 3, 2, 4}))
	fmt.Printf("Tabulated: %v\n", solveTabulated([]int{1, 3, 2, 4}))
}
