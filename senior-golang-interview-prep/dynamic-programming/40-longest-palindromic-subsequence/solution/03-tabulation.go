package main

func solveTabulated(s string) int {
	n := len(s)
	if n == 0 {
		return 0
	}
	dp := make([][]int, n)
	for index := range dp {
		dp[index] = make([]int, n)
	}
	for left := n - 1; left >= 0; left-- {
		dp[left][left] = 1
		for right := left + 1; right < n; right++ {
			if s[left] == s[right] {
				dp[left][right] = 2
				if left+1 < right {
					dp[left][right] += dp[left+1][right-1]
				}
			} else {
				dp[left][right] = maxInt(dp[left+1][right], dp[left][right-1])
			}
		}
	}
	return dp[0][n-1]
}
