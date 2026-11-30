package main

func solveMemo(nums []int) int {
	earnedPoints := points(nums)
	memo := make([]int, len(earnedPoints))
	for position := range memo {
		memo[position] = -1
	}
	return memoHelper(earnedPoints, 0, memo)
}

func memoHelper(earnedPoints []int, value int, memo []int) int {
	if value >= len(earnedPoints) {
		return 0
	}
	if memo[value] != -1 {
		return memo[value]
	}
	a := maxInt(memoHelper(earnedPoints, value+1, memo), earnedPoints[value]+memoHelper(earnedPoints, value+2, memo))
	memo[value] = a
	return a
}
