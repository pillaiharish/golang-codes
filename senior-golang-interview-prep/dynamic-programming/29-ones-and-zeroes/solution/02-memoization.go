package main

func solveMemo(strs []string, m, n int) int {
	items := costs(strs)
	memo := make(map[[3]int]int)
	return memoHelper(items, 0, m, n, memo)
}

func memoHelper(items []item, index, z, o int, memo map[[3]int]int) int {
	if index == len(items) {
		return 0
	}
	key := [3]int{index, z, o}
	if answer, ok := memo[key]; ok {
		return answer
	}
	answer := memoHelper(items, index+1, z, o, memo)
	value := items[index]
	if value.zeros <= z && value.ones <= o {
		answer = maxInt(answer, 1+memoHelper(items, index+1, z-value.zeros, o-value.ones, memo))
	}
	memo[key] = answer
	return answer
}
