package main

func solveOptimized(n int) int {
	if n == 0 {
		return 0
	}
	if n <= 2 {
		return 1
	}
	prev3, prev2, prev1 := 0, 1, 1
	for index := 3; index <= n; index++ {
		current := prev1 + prev2 + prev3
		prev3 = prev2
		prev2 = prev1
		prev1 = current
	}
	return prev1
}
