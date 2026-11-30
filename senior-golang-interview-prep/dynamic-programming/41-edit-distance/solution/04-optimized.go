package main

func solveOptimized(a, b string) int {
	if len(a) < len(b) {
		a, b = b, a
	}
	dp := make([]int, len(b)+1)
	for secondIndex := range dp {
		dp[secondIndex] = secondIndex
	}
	for firstIndex := 1; firstIndex <= len(a); firstIndex++ {
		diagonal := dp[0]
		dp[0] = firstIndex
		for secondIndex := 1; secondIndex <= len(b); secondIndex++ {
			old := dp[secondIndex]
			if a[firstIndex-1] == b[secondIndex-1] {
				dp[secondIndex] = diagonal
			} else {
				dp[secondIndex] = 1 + minInt(dp[secondIndex], minInt(dp[secondIndex-1], diagonal))
			}
			diagonal = old
		}
	}
	return dp[len(b)]
}
