package main

func solveOptimized(prices []int, fee int) int {
	nextCash, nextHold := 0, 0
	for day := len(prices) - 1; day >= 0; day-- {
		buy := -prices[day] + nextHold
		currentCash := maxInt(nextCash, buy)
		sell := prices[day] - fee + nextCash
		currentHold := maxInt(nextHold, sell)
		nextCash = currentCash
		nextHold = currentHold
	}
	return nextCash
}
