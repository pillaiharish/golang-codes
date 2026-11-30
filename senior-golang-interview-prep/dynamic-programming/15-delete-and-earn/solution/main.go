package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive([]int{2, 2, 3, 3, 3, 4}))
	fmt.Println("Memo:", solveMemo([]int{2, 2, 3, 3, 3, 4}))
	fmt.Println("Tabulated:", solveTabulated([]int{2, 2, 3, 3, 3, 4}))
	fmt.Println("Optimized:", solveOptimized([]int{2, 2, 3, 3, 3, 4}))
}
