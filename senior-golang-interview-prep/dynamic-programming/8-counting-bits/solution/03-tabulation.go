package main

func solveTabulated(n int) []int {
	out := make([]int, n+1)
	for index := 1; index <= n; index++ {
		out[index] = out[index>>1] + (index & 1)
	}
	return out
}
