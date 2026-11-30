package main

func solveTabulated(prices []int, fee int) int {
	dp := make([][2]int, len(prices)+1)
	// dp[day][0]: best profit when free to buy; dp[day][1]: when holding.
	for day := len(prices) - 1; day >= 0; day-- {
		skipBuy := dp[day+1][0]
		buy := -prices[day] + dp[day+1][1]
		dp[day][0] = maxInt(skipBuy, buy)
		skipSell := dp[day+1][1]
		sell := prices[day] - fee + dp[day+1][0]
		dp[day][1] = maxInt(skipSell, sell)
	}
	return dp[0][0]
}
