package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive("ab", "cd", "acbd"))
	fmt.Println("Memo:", solveMemo("ab", "cd", "acbd"))
	fmt.Println("Tabulated:", solveTabulated("ab", "cd", "acbd"))
	fmt.Println("Optimized:", solveOptimized("ab", "cd", "acbd"))
}
