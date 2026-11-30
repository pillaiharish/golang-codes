package main

func solveTabulated(nums []int) int {
	balloons := padded(nums)
	n := len(balloons)
	dp := make([][]int, n)
	for index := range dp {
		dp[index] = make([]int, n)
	}
	for gap := 2; gap < n; gap++ {
		for left := 0; left+gap < n; left++ {
			right := left + gap
			for last := left + 1; last < right; last++ {
				dp[left][right] = maxInt(dp[left][right], dp[left][last]+balloons[left]*balloons[last]*balloons[right]+dp[last][right])
			}
		}
	}
	return dp[0][n-1]
}
