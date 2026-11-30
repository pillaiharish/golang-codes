package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive([]string{"0", "1", "01"}, 1, 1))
	fmt.Println("Memo:", solveMemo([]string{"0", "1", "01"}, 1, 1))
	fmt.Println("Tabulated:", solveTabulated([]string{"0", "1", "01"}, 1, 1))
	fmt.Println("Optimized:", solveOptimized([]string{"0", "1", "01"}, 1, 1))
}
