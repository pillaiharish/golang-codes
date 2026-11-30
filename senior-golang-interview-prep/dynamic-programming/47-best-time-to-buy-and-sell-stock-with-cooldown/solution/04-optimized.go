package main

func solveOptimized(prices []int) int {
	nextCash, nextHold := 0, 0
	cashAfterCooldown := 0
	for day := len(prices) - 1; day >= 0; day-- {
		buy := -prices[day] + nextHold
		currentCash := maxInt(nextCash, buy)
		sell := prices[day] + cashAfterCooldown
		currentHold := maxInt(nextHold, sell)
		cashAfterCooldown = nextCash
		nextCash = currentCash
		nextHold = currentHold
	}
	return nextCash
}
