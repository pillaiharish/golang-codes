package main

func solveOptimized(n int) int {
	if n <= 1 {
		return n
	}
	prev2 := 0
	prev1 := 1
	for index := 2; index <= n; index++ {
		current := prev1 + prev2
		prev2 = prev1
		prev1 = current
	}
	return prev1
}
