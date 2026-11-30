package main

func solveRecursive(n int) int {
	if n <= 1 {
		return 1
	}
	return solveRecursive(n-1) + solveRecursive(n-2)
}
