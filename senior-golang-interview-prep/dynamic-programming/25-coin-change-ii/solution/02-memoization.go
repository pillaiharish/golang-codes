package main

func solveMemo(coins []int, amount int) int {
	memo := make([][]int, len(coins)+1)
	for row := range memo {
		memo[row] = make([]int, amount+1)
		for col := range memo[row] {
			memo[row][col] = -1
		}
	}
	return memoHelper(coins, 0, amount, memo)
}

func memoHelper(coins []int, index, amountLeft int, memo [][]int) int {
	if amountLeft == 0 {
		return 1
	}
	if index == len(coins) {
		return 0
	}
	if memo[index][amountLeft] != -1 {
		return memo[index][amountLeft]
	}
	answer := memoHelper(coins, index+1, amountLeft, memo)
	if coins[index] <= amountLeft {
		answer += memoHelper(coins, index, amountLeft-coins[index], memo)
	}
	memo[index][amountLeft] = answer
	return answer
}
