package main

func solveTabulated(nums []int) bool {
	total := 0
	for _, x := range nums {
		total += x
	}
	if total%2 != 0 {
		return false
	}
	target := total / 2

	// dp[i][s]: can the first i numbers make sum s?
	dp := make([][]bool, len(nums)+1)
	for i := range dp {
		dp[i] = make([]bool, target+1)
		dp[i][0] = true
	}

	for i := 1; i <= len(nums); i++ {
		num := nums[i-1]
		for s := 1; s <= target; s++ {
			skip := dp[i-1][s]
			take := false
			if s >= num {
				take = dp[i-1][s-num]
			}
			dp[i][s] = take || skip
		}
	}

	return dp[len(nums)][target]
}
