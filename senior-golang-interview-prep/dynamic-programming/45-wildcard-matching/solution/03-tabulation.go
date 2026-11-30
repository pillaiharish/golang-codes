package main

func solveTabulated(s, p string) bool {
	m, n := len(s), len(p)
	dp := make([][]bool, m+1)
	for firstIndex := range dp {
		dp[firstIndex] = make([]bool, n+1)
	}
	dp[m][n] = true
	for firstIndex := m; firstIndex >= 0; firstIndex-- {
		for secondIndex := n - 1; secondIndex >= 0; secondIndex-- {
			if p[secondIndex] == '*' {
				dp[firstIndex][secondIndex] = dp[firstIndex][secondIndex+1] || (firstIndex < m && dp[firstIndex+1][secondIndex])
			} else {
				dp[firstIndex][secondIndex] = firstIndex < m && (p[secondIndex] == '?' || p[secondIndex] == s[firstIndex]) && dp[firstIndex+1][secondIndex+1]
			}
		}
	}
	return dp[0][0]
}
