package main

func solveTabulated(a, b string) int {
	dp := make([][]int, len(a)+1)
	for firstIndex := range dp {
		dp[firstIndex] = make([]int, len(b)+1)
	}
	for firstIndex := 1; firstIndex <= len(a); firstIndex++ {
		for secondIndex := 1; secondIndex <= len(b); secondIndex++ {
			if a[firstIndex-1] == b[secondIndex-1] {
				dp[firstIndex][secondIndex] = 1 + dp[firstIndex-1][secondIndex-1]
			} else {
				dp[firstIndex][secondIndex] = maxInt(dp[firstIndex-1][secondIndex], dp[firstIndex][secondIndex-1])
			}
		}
	}
	return dp[len(a)][len(b)]
}
