package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive("ab", "b"))
	fmt.Println("Memo:", solveMemo("ab", "b"))
	fmt.Println("Tabulated:", solveTabulated("ab", "b"))
	fmt.Println("Optimized:", solveOptimized("ab", "b"))
}
