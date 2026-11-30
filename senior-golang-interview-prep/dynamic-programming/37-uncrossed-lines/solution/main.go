package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive([]int{1, 3, 2}, []int{1, 2, 3}))
	fmt.Println("Memo:", solveMemo([]int{1, 3, 2}, []int{1, 2, 3}))
	fmt.Println("Tabulated:", solveTabulated([]int{1, 3, 2}, []int{1, 2, 3}))
	fmt.Println("Optimized:", solveOptimized([]int{1, 3, 2}, []int{1, 2, 3}))
}
