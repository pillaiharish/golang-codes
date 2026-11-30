package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive([]int{4, 1, 2, 7}))
	fmt.Println("Memo:", solveMemo([]int{4, 1, 2, 7}))
	fmt.Println("Tabulated:", solveTabulated([]int{4, 1, 2, 7}))
	fmt.Println("Optimized:", solveOptimized([]int{4, 1, 2, 7}))
}
