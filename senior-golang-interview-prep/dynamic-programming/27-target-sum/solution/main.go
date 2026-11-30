package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive([]int{0, 1}, 1))
	fmt.Println("Memo:", solveMemo([]int{0, 1}, 1))
	fmt.Println("Tabulated:", solveTabulated([]int{0, 1}, 1))
	fmt.Println("Optimized:", solveOptimized([]int{0, 1}, 1))
}
