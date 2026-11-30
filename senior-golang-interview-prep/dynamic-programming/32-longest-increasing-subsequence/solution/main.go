package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive([]int{3, 1, 2, 5}))
	fmt.Println("Memo:", solveMemo([]int{3, 1, 2, 5}))
	fmt.Println("Tabulated:", solveTabulated([]int{3, 1, 2, 5}))
	fmt.Println("Optimized:", solveOptimized([]int{3, 1, 2, 5}))
}
