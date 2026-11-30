package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive(4))
	fmt.Println("Memo:", solveMemo(4))
	fmt.Println("Tabulated:", solveTabulated(4))
	fmt.Println("Optimized:", solveOptimized(4))
}
