package main

// holding=0 means no share; holding=1 means one share.
func solveRecursive(prices []int, fee int) int {
	return tradeRecursive(prices, fee, 0, 0)
}

func tradeRecursive(prices []int, fee int, day, holding int) int {
	if day >= len(prices) {
		return 0
	}
	skip := tradeRecursive(prices, fee, day+1, holding)
	var take int
	if holding == 0 {
		// Buy today, then decide what to do tomorrow.
		take = -prices[day] + tradeRecursive(prices, fee, day+1, 1)
	} else {
		// Sell today; pay the fee once.
		take = prices[day] - fee + tradeRecursive(prices, fee, day+1, 0)
	}
	answer := maxInt(skip, take)
	return answer
}
