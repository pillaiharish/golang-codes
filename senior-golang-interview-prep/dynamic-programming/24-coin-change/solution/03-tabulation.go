package main

func solveTabulated(coins []int, amount int) int {
	inf := amount + 1
	dp := make([]int, amount+1)
	for amountLeft := 1; amountLeft <= amount; amountLeft++ {
		dp[amountLeft] = inf
		for _, coin := range coins {
			if coin <= amountLeft && dp[amountLeft-coin] != inf {
				dp[amountLeft] = minInt(dp[amountLeft], dp[amountLeft-coin]+1)
			}
		}
	}
	if dp[amount] == inf {
		return -1
	}
	return dp[amount]
}
