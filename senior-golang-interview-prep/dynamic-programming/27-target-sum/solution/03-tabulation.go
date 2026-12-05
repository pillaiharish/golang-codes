package main

func solveTabulated(nums []int, target int) int {
	total := 0
	for _, x := range nums {
		total += x
	}
	if target > total || target < -total || (total+target)%2 != 0 {
		return 0
	}
	P := (total + target) / 2

	// dp[i][s]: subsets of the first i numbers with sum s.
	dp := make([][]int, len(nums)+1)
	for i := range dp {
		dp[i] = make([]int, P+1)
	}
	dp[0][0] = 1

	for i := 1; i <= len(nums); i++ {
		num := nums[i-1]
		for s := 0; s <= P; s++ {
			skip := dp[i-1][s]
			take := 0
			if s >= num {
				take = dp[i-1][s-num]
			}
			dp[i][s] = take + skip
		}
	}

	return dp[len(nums)][P]
}
