package main

func solveOptimized(prices []int) int {
	limit := 4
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
