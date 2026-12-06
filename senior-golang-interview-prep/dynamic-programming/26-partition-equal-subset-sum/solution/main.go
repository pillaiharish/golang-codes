package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive([]int{1, 5, 11, 5}))
	fmt.Println("Memo:", solveMemo([]int{1, 5, 11, 5}))
	fmt.Println("Tabulated:", solveTabulated([]int{1, 5, 11, 5}))
	fmt.Println("Optimized:", solveOptimized([]int{1, 5, 11, 5}))
}
