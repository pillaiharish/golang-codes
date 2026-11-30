package main

func solveOptimized(a, b string) int {
	if len(a) < len(b) {
		a, b = b, a
	}
	dp := make([]int, len(b)+1)
	for firstIndex := 1; firstIndex <= len(a); firstIndex++ {
		diagonal := 0
		for secondIndex := 1; secondIndex <= len(b); secondIndex++ {
			old := dp[secondIndex]
			if a[firstIndex-1] == b[secondIndex-1] {
				dp[secondIndex] = diagonal + 1
			} else {
				dp[secondIndex] = maxInt(dp[secondIndex], dp[secondIndex-1])
			}
			diagonal = old
		}
	}
	return dp[len(b)]
}
