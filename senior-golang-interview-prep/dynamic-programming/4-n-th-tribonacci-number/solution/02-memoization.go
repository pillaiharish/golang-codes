package main

func solveMemo(n int) int {
	memo := make([]int, n+1)
	return tribonacciMemoHelper(n, memo)
}

func tribonacciMemoHelper(n int, memo []int) int {
	if n == 0 {
		return 0
	}
	if n <= 2 {
		return 1
	}
	// Every non-base answer is positive, so zero means not computed here.
	if memo[n] != 0 {
		return memo[n]
	}
	memo[n] = tribonacciMemoHelper(n-1, memo) + tribonacciMemoHelper(n-2, memo) + tribonacciMemoHelper(n-3, memo)
	return memo[n]
}
