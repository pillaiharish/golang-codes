package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive([][]int{{2, 3}, {2, 4}, {3, 5}}))
	fmt.Println("Memo:", solveMemo([][]int{{2, 3}, {2, 4}, {3, 5}}))
	fmt.Println("Tabulated:", solveTabulated([][]int{{2, 3}, {2, 4}, {3, 5}}))
	fmt.Println("Optimized:", solveOptimized([][]int{{2, 3}, {2, 4}, {3, 5}}))
}
