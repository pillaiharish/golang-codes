package main

func solveRecursive(coins []int, amount int) int {
	return recurse(coins, 0, amount)
}

func recurse(coins []int, index, amountLeft int) int {
	if amountLeft == 0 {
		return 1
	}
	if index == len(coins) {
		return 0
	}
	answer := recurse(coins, index+1, amountLeft)
	if coins[index] <= amountLeft {
		answer += recurse(coins, index, amountLeft-coins[index])
	}
	return answer
}
