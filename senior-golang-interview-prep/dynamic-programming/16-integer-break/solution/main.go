package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive(2))
	fmt.Println("Memo:", solveMemo(2))
	fmt.Println("Tabulated:", solveTabulated(2))
	fmt.Println("Optimized:", solveOptimized(2))
}
