package main

func solveMemo(k int, prices []int) int {
	limit := 2 * minInt(k, len(prices)/2)
	memo := make([][]int, len(prices))
	for day := range memo {
		memo[day] = make([]int, limit)
		for action := range memo[day] {
			memo[day][action] = -1
		}
	}
	return tradeMemo(prices, 0, 0, limit, memo)
}

// Actions alternate: buy, sell, buy, sell. A sale completes a transaction.
func tradeMemo(prices []int, day, action, limit int, memo [][]int) int {
	if day == len(prices) || action == limit {
		return 0
	}
	if memo[day][action] != -1 {
		return memo[day][action]
	}
	skip := tradeMemo(prices, day+1, action, limit, memo)
	var take int
	if action%2 == 0 {
		take = -prices[day] + tradeMemo(prices, day+1, action+1, limit, memo)
	} else {
		take = prices[day] + tradeMemo(prices, day+1, action+1, limit, memo)
	}
	answer := maxInt(skip, take)
	memo[day][action] = answer
	return answer
}
