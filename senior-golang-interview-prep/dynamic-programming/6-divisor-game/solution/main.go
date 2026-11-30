package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive(1))
	fmt.Println("Memo:", solveMemo(1))
	fmt.Println("Tabulated:", solveTabulated(1))
	fmt.Println("Optimized:", solveOptimized(1))
}
