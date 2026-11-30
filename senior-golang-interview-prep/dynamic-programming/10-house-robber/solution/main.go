package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive([]int{3, 2, 5, 10, 7}))
	fmt.Println("Memo:", solveMemo([]int{3, 2, 5, 10, 7}))
	fmt.Println("Tabulated:", solveTabulated([]int{3, 2, 5, 10, 7}))
	fmt.Println("Optimized:", solveOptimized([]int{3, 2, 5, 10, 7}))
}
