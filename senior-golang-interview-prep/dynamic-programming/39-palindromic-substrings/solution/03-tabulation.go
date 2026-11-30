package main

func solveTabulated(s string) int {
	n := len(s)
	dp := make([][]bool, n)
	for index := range dp {
		dp[index] = make([]bool, n)
	}
	count := 0
	for length := 1; length <= n; length++ {
		for left := 0; left+length <= n; left++ {
			right := left + length - 1
			dp[left][right] = s[left] == s[right] && (length <= 2 || dp[left+1][right-1])
			if dp[left][right] {
				count++
			}
		}
	}
	return count
}
