package main

func solveRecursive(stones []int) int {
	s := total(stones)
	return s - 2*recurse(stones, 0, s/2)
}

func recurse(stones []int, index, left int) int {
	if index == len(stones) {
		return 0
	}
	answer := recurse(stones, index+1, left)
	if stones[index] <= left {
		answer = maxInt(answer, stones[index]+recurse(stones, index+1, left-stones[index]))
	}
	return answer
}
