package main

func solveTabulated(s string) string {
	n := len(s)
	dp := make([][]bool, n)
	for index := range dp {
		dp[index] = make([]bool, n)
	}
	start, size := 0, 0
	for length := 1; length <= n; length++ {
		for left := 0; left+length <= n; left++ {
			right := left + length - 1
			dp[left][right] = s[left] == s[right] && (length <= 2 || dp[left+1][right-1])
			if dp[left][right] && length > size {
				start, size = left, length
			}
		}
	}
	return s[start : start+size]
}
