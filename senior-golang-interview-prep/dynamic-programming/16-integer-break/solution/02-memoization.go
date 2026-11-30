package main

func solveMemo(n int) int {
	memo := make([]int, n+1)
	for position := range memo {
		memo[position] = -1
	}
	return memoHelper(n, memo)
}

func memoHelper(k int, memo []int) int {
	if k < 2 {
		return 0
	}
	if memo[k] != -1 {
		return memo[k]
	}
	best := 0
	for otherIndex := 1; otherIndex < k; otherIndex++ {
		best = maxInt(best, otherIndex*maxInt(k-otherIndex, memoHelper(k-otherIndex, memo)))
	}
	memo[k] = best
	return best
}
