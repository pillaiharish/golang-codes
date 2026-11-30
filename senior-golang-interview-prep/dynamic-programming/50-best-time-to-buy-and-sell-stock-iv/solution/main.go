package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive(1, []int{1, 4, 2, 7}))
	fmt.Println("Memo:", solveMemo(1, []int{1, 4, 2, 7}))
	fmt.Println("Tabulated:", solveTabulated(1, []int{1, 4, 2, 7}))
	fmt.Println("Optimized:", solveOptimized(1, []int{1, 4, 2, 7}))
}
