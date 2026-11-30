package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive(6))
	fmt.Println("Memo:", solveMemo(6))
	fmt.Println("Tabulated:", solveTabulated(6))
	fmt.Println("Optimized:", solveOptimized(6))
}
