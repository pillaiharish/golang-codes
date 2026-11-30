package main

func solveMemo(n int) int {
	memo := make([]int, n+1)
	return stairsMemoHelper(n, memo)
}

func stairsMemoHelper(n int, memo []int) int {
	if n <= 1 {
		return 1
	}
	// Every non-base answer is positive, so zero means not computed here.
	if memo[n] != 0 {
		return memo[n]
	}
	memo[n] = stairsMemoHelper(n-1, memo) + stairsMemoHelper(n-2, memo)
	return memo[n]
}
