package main

func solveMemo(coins []int, amount int) int {
	inf := amount + 1
	memo := make([]int, amount+1)
	for position := range memo {
		memo[position] = -1
	}
	answer := memoHelper(coins, inf, amount, memo)
	if answer == inf {
		return -1
	}
	return answer
}

func memoHelper(coins []int, inf int, amountLeft int, memo []int) int {
	if amountLeft == 0 {
		return 0
	}
	if memo[amountLeft] != -1 {
		return memo[amountLeft]
	}
	best := inf
	for _, coin := range coins {
		if coin <= amountLeft {
			previous := memoHelper(coins, inf, amountLeft-coin, memo)
			if previous != inf {
				best = minInt(best, previous+1)
			}
		}
	}
	memo[amountLeft] = best
	return best
}
