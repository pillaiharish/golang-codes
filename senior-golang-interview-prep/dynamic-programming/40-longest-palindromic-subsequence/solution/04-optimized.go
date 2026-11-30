package main

func solveOptimized(s string) int {
	n := len(s)
	if n == 0 {
		return 0
	}
	dp := make([]int, n)
	for left := n - 1; left >= 0; left-- {
		diagonal := 0
		dp[left] = 1
		for right := left + 1; right < n; right++ {
			below := dp[right]
			if s[left] == s[right] {
				dp[right] = 2 + diagonal
			} else {
				dp[right] = maxInt(dp[right], dp[right-1])
			}
			diagonal = below
		}
	}
	return dp[n-1]
}
