package main

func solveTabulated(k int, prices []int) int {
	limit := 2 * minInt(k, len(prices)/2)
	dp := make([][]int, len(prices)+1)
	for day := range dp {
		dp[day] = make([]int, limit+1)
	}
	for day := len(prices) - 1; day >= 0; day-- {
		for action := limit - 1; action >= 0; action-- {
			skip := dp[day+1][action]
			var take int
			if action%2 == 0 {
				take = -prices[day] + dp[day+1][action+1]
			} else {
				take = prices[day] + dp[day+1][action+1]
			}
			dp[day][action] = maxInt(skip, take)
		}
	}
	return dp[0][0]
}
