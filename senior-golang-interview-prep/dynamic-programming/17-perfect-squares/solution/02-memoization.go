package main

func solveMemo(n int) int {
	memo := make([]int, n+1)
	for position := range memo {
		memo[position] = -1
	}
	return memoHelper(n, memo)
}

func memoHelper(a int, memo []int) int {
	if a == 0 {
		return 0
	}
	if memo[a] != -1 {
		return memo[a]
	}
	best := a
	for q := 1; q*q <= a; q++ {
		best = minInt(best, 1+memoHelper(a-q*q, memo))
	}
	memo[a] = best
	return best
}
