package main

func solveOptimized(a, b string) int {
	if len(a) < len(b) {
		a, b = b, a
	}
	dp := make([]int, len(b)+1)
	for secondIndex := 1; secondIndex <= len(b); secondIndex++ {
		dp[secondIndex] = dp[secondIndex-1] + int(b[secondIndex-1])
	}
	for firstIndex := 1; firstIndex <= len(a); firstIndex++ {
		diagonal := dp[0]
		dp[0] += int(a[firstIndex-1])
		for secondIndex := 1; secondIndex <= len(b); secondIndex++ {
			old := dp[secondIndex]
			if a[firstIndex-1] == b[secondIndex-1] {
				dp[secondIndex] = diagonal
			} else {
				dp[secondIndex] = minInt(int(a[firstIndex-1])+dp[secondIndex], int(b[secondIndex-1])+dp[secondIndex-1])
			}
			diagonal = old
		}
	}
	return dp[len(b)]
}
