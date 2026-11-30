package main

func solveMemo(n int) int {
	memo := make([]int, n+1)
	return fibMemoHelper(n, memo)
}

func fibMemoHelper(n int, memo []int) int {
	if n <= 1 {
		return n
	}
	// Every non-base answer is positive, so zero means not computed here.
	if memo[n] != 0 {
		return memo[n]
	}
	memo[n] = fibMemoHelper(n-1, memo) + fibMemoHelper(n-2, memo)
	return memo[n]
}
