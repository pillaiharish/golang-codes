package main

func solveOptimized(k int, prices []int) int {
	if k >= len(prices)/2 {
		profit := 0
		for day := 1; day < len(prices); day++ {
			profit += maxInt(0, prices[day]-prices[day-1])
		}
		return profit
	}
	limit := 2 * minInt(k, len(prices)/2)
	next := make([]int, limit+1)
	for day := len(prices) - 1; day >= 0; day-- {
		current := make([]int, limit+1)
		for action := limit - 1; action >= 0; action-- {
			skip := next[action]
			var take int
			if action%2 == 0 {
				take = -prices[day] + next[action+1]
			} else {
				take = prices[day] + next[action+1]
			}
			current[action] = maxInt(skip, take)
		}
		next = current
	}
	return next[0]
}
