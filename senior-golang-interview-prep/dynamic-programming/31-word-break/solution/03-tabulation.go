package main

func solveTabulated(s string, words []string) bool {
	dict := dictionary(words)
	dp := make([]bool, len(s)+1)
	dp[0] = true
	for end := 1; end <= len(s); end++ {
		for start := 0; start < end; start++ {
			if dp[start] && dict[s[start:end]] {
				dp[end] = true
				break
			}
		}
	}
	return dp[len(s)]
}
