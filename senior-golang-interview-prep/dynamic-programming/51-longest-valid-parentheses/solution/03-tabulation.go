package main

func solveTabulated(s string) int {
	dp := make([]int, len(s))
	best := 0
	for index := 0; index < len(s); index++ {
		if s[index] != ')' {
			continue
		}
		previous := 0
		if index > 0 {
			previous = dp[index-1]
		}
		opening := index - previous - 1
		if opening >= 0 && s[opening] == '(' {
			dp[index] = previous + 2
			if opening > 0 {
				dp[index] += dp[opening-1]
			}
			best = maxInt(best, dp[index])
		}
	}
	return best
}
