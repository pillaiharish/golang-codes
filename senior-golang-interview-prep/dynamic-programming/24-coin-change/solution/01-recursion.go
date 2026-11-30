package main

func solveRecursive(coins []int, amount int) int {
	inf := amount + 1
	answer := recurse(coins, inf, amount)
	if answer == inf {
		return -1
	}
	return answer
}

func recurse(coins []int, inf int, amountLeft int) int {
	if amountLeft == 0 {
		return 0
	}
	best := inf
	for _, coin := range coins {
		if coin <= amountLeft {
			previous := recurse(coins, inf, amountLeft-coin)
			if previous != inf {
				best = minInt(best, previous+1)
			}
		}
	}
	return best
}
