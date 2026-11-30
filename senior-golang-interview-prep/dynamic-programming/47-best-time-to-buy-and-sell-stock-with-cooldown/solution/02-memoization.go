package main

// holding=0 means no share; holding=1 means one share.
func solveMemo(prices []int) int {
	memo := make([][2]int, len(prices))
	for day := range memo {
		memo[day] = [2]int{-1, -1}
	}
	return tradeMemo(prices, 0, 0, memo)
}

func tradeMemo(prices []int, day, holding int, memo [][2]int) int {
	if day >= len(prices) {
		return 0
	}
	if memo[day][holding] != -1 {
		return memo[day][holding]
	}
	skip := tradeMemo(prices, day+1, holding, memo)
	var take int
	if holding == 0 {
		// Buy today, then decide what to do tomorrow.
		take = -prices[day] + tradeMemo(prices, day+1, 1, memo)
	} else {
		// Sell today; buying tomorrow is forbidden.
		take = prices[day] + tradeMemo(prices, day+2, 0, memo)
	}
	answer := maxInt(skip, take)
	memo[day][holding] = answer
	return answer
}
