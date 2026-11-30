package main

func solveOptimized(a, b, s string) bool {
	if len(a)+len(b) != len(s) {
		return false
	}
	if len(a) < len(b) {
		a, b = b, a
	}
	dp := make([]bool, len(b)+1)
	dp[0] = true
	for secondIndex := 1; secondIndex <= len(b); secondIndex++ {
		dp[secondIndex] = dp[secondIndex-1] && b[secondIndex-1] == s[secondIndex-1]
	}
	for firstIndex := 1; firstIndex <= len(a); firstIndex++ {
		dp[0] = dp[0] && a[firstIndex-1] == s[firstIndex-1]
		for secondIndex := 1; secondIndex <= len(b); secondIndex++ {
			dp[secondIndex] = (dp[secondIndex] && a[firstIndex-1] == s[firstIndex+secondIndex-1]) || (dp[secondIndex-1] && b[secondIndex-1] == s[firstIndex+secondIndex-1])
		}
	}
	return dp[len(b)]
}
