package main

func solveTabulated(a, b, s string) bool {
	if len(a)+len(b) != len(s) {
		return false
	}
	dp := make([][]bool, len(a)+1)
	for firstIndex := range dp {
		dp[firstIndex] = make([]bool, len(b)+1)
	}
	dp[0][0] = true
	for firstIndex := 0; firstIndex <= len(a); firstIndex++ {
		for secondIndex := 0; secondIndex <= len(b); secondIndex++ {
			if firstIndex > 0 && a[firstIndex-1] == s[firstIndex+secondIndex-1] {
				dp[firstIndex][secondIndex] = dp[firstIndex][secondIndex] || dp[firstIndex-1][secondIndex]
			}
			if secondIndex > 0 && b[secondIndex-1] == s[firstIndex+secondIndex-1] {
				dp[firstIndex][secondIndex] = dp[firstIndex][secondIndex] || dp[firstIndex][secondIndex-1]
			}
		}
	}
	return dp[len(a)][len(b)]
}
