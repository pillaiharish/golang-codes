package main

func solveTabulated(s string) int {
	dp := make([]int, len(s)+1)
	dp[0] = 1
	for length := 1; length <= len(s); length++ {
		if s[length-1] != '0' {
			dp[length] += dp[length-1]
		}
		if length >= 2 {
			value := int(s[length-2]-'0')*10 + int(s[length-1]-'0')
			if value >= 10 && value <= 26 {
				dp[length] += dp[length-2]
			}
		}
	}
	return dp[len(s)]
}
