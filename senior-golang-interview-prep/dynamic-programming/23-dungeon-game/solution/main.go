package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive([][]int{{-3, 5}, {-1, -2}}))
	fmt.Println("Memo:", solveMemo([][]int{{-3, 5}, {-1, -2}}))
	fmt.Println("Tabulated:", solveTabulated([][]int{{-3, 5}, {-1, -2}}))
	fmt.Println("Optimized:", solveOptimized([][]int{{-3, 5}, {-1, -2}}))
}
