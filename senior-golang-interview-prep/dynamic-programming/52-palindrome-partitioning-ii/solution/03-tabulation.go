package main

func solveTabulated(s string) int {
	if len(s) == 0 {
		return 0
	}
	pal := palindromes(s)
	dp := make([]int, len(s)+1)
	for end := 1; end <= len(s); end++ {
		dp[end] = end
		for start := 0; start < end; start++ {
			if pal[start][end-1] {
				dp[end] = minInt(dp[end], dp[start]+1)
			}
		}
	}
	return dp[len(s)] - 1
}
