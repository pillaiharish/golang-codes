package main

// holding=0 means no share; holding=1 means one share.
func solveRecursive(prices []int) int {
	return tradeRecursive(prices, 0, 0)
}

func tradeRecursive(prices []int, day, holding int) int {
	if day >= len(prices) {
		return 0
	}
	skip := tradeRecursive(prices, day+1, holding)
	var take int
	if holding == 0 {
		// Buy today, then decide what to do tomorrow.
		take = -prices[day] + tradeRecursive(prices, day+1, 1)
	} else {
		// Sell today; buying tomorrow is forbidden.
		take = prices[day] + tradeRecursive(prices, day+2, 0)
	}
	answer := maxInt(skip, take)
	return answer
}
