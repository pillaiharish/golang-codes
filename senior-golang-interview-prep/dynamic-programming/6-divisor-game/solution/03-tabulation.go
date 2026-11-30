package main

func solveTabulated(n int) bool {
	dp := make([]bool, n+1)
	for k := 2; k <= n; k++ {
		for value := 1; value < k; value++ {
			if k%value == 0 && !dp[k-value] {
				dp[k] = true
				break
			}
		}
	}
	return dp[n]
}
