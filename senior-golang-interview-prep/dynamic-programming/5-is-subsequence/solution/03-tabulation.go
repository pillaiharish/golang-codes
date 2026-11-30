package main

func solveTabulated(s, t string) bool {
	dp := make([][]bool, len(s)+1)
	for index := range dp {
		dp[index] = make([]bool, len(t)+1)
	}
	for otherIndex := 0; otherIndex <= len(t); otherIndex++ {
		dp[0][otherIndex] = true
	}
	for index := 1; index <= len(s); index++ {
		for otherIndex := 1; otherIndex <= len(t); otherIndex++ {
			dp[index][otherIndex] = dp[index][otherIndex-1] || (s[index-1] == t[otherIndex-1] && dp[index-1][otherIndex-1])
		}
	}
	return dp[len(s)][len(t)]
}
