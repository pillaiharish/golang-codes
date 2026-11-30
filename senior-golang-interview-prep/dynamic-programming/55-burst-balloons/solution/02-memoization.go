package main

func solveMemo(nums []int) int {
	balloons := padded(nums)
	memo := make([][]int, len(balloons))
	for row := range memo {
		memo[row] = make([]int, len(balloons))
		for col := range memo[row] {
			memo[row][col] = -1
		}
	}
	return memoHelper(balloons, 0, len(balloons)-1, memo)
}

func memoHelper(balloons []int, left, right int, memo [][]int) int {
	if right-left < 2 {
		return 0
	}
	if memo[left][right] != -1 {
		return memo[left][right]
	}
	best := 0
	for last := left + 1; last < right; last++ {
		best = maxInt(best, memoHelper(balloons, left, last, memo)+balloons[left]*balloons[last]*balloons[right]+memoHelper(balloons, last, right, memo))
	}
	memo[left][right] = best
	return best
}
