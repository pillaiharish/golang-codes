package main

func solveTabulated(a, b string) int {
	dp := make([][]int, len(a)+1)
	for firstIndex := range dp {
		dp[firstIndex] = make([]int, len(b)+1)
		dp[firstIndex][0] = firstIndex
	}
	for secondIndex := 0; secondIndex <= len(b); secondIndex++ {
		dp[0][secondIndex] = secondIndex
	}
	for firstIndex := 1; firstIndex <= len(a); firstIndex++ {
		for secondIndex := 1; secondIndex <= len(b); secondIndex++ {
			if a[firstIndex-1] == b[secondIndex-1] {
				dp[firstIndex][secondIndex] = dp[firstIndex-1][secondIndex-1]
			} else {
				dp[firstIndex][secondIndex] = 1 + minInt(dp[firstIndex-1][secondIndex], minInt(dp[firstIndex][secondIndex-1], dp[firstIndex-1][secondIndex-1]))
			}
		}
	}
	return dp[len(a)][len(b)]
}
