package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive([]int{5, 2, 6, 1, 4}))
	fmt.Println("Memo:", solveMemo([]int{5, 2, 6, 1, 4}))
	fmt.Println("Tabulated:", solveTabulated([]int{5, 2, 6, 1, 4}))
	fmt.Println("Optimized:", solveOptimized([]int{5, 2, 6, 1, 4}))
}
