package main

func solveOptimized(nums []int, target int) int {
	total := 0
	for _, x := range nums {
		total += x
	}
	if target > total || target < -total || (total+target)%2 != 0 {
		return 0
	}
	P := (total + target) / 2

	dp := make([]int, P+1)
	dp[0] = 1 // One empty subset makes sum 0.

	for _, num := range nums {
		for s := P; s >= num; s-- {
			dp[s] += dp[s-num]
		}
	}
	return dp[P]
}
