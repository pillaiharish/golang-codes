package main

func solveRecursive(n int) int {
	if n == 0 {
		return 0
	}
	if n <= 2 {
		return 1
	}
	return solveRecursive(n-1) + solveRecursive(n-2) + solveRecursive(n-3)
}
