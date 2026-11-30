package main

func solveRecursive(strs []string, m, n int) int {
	items := costs(strs)
	return recurse(items, 0, m, n)
}

func recurse(items []item, index, z, o int) int {
	if index == len(items) {
		return 0
	}
	answer := recurse(items, index+1, z, o)
	value := items[index]
	if value.zeros <= z && value.ones <= o {
		answer = maxInt(answer, 1+recurse(items, index+1, z-value.zeros, o-value.ones))
	}
	return answer
}
