package main

func solveOptimized(s string, words []string) bool {
	dict := dictionary(words)
	limit := 0
	for _, w := range words {
		limit = maxInt(limit, len(w))
	}
	dp := make([]bool, len(s)+1)
	dp[0] = true
	for end := 1; end <= len(s); end++ {
		for size := 1; size <= limit && size <= end; size++ {
			if dp[end-size] && dict[s[end-size:end]] {
				dp[end] = true
				break
			}
		}
	}
	return dp[len(s)]
}
