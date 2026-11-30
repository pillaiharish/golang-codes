package main

func solveRecursive(n int) []int {
	out := make([]int, n+1)
	for index := range out {
		out[index] = recurse(index)
	}
	return out
}

func recurse(value int) int {
	if value == 0 {
		return 0
	}
	answer := recurse(value>>1) + (value & 1)
	return answer
}
