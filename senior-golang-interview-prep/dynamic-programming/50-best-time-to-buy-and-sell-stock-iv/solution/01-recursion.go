package main

func solveRecursive(k int, prices []int) int {
	limit := 2 * minInt(k, len(prices)/2)
	return tradeRecursive(prices, 0, 0, limit)
}

// Actions alternate: buy, sell, buy, sell. A sale completes a transaction.
func tradeRecursive(prices []int, day, action, limit int) int {
	if day == len(prices) || action == limit {
		return 0
	}
	skip := tradeRecursive(prices, day+1, action, limit)
	var take int
	if action%2 == 0 {
		take = -prices[day] + tradeRecursive(prices, day+1, action+1, limit)
	} else {
		take = prices[day] + tradeRecursive(prices, day+1, action+1, limit)
	}
	answer := maxInt(skip, take)
	return answer
}
