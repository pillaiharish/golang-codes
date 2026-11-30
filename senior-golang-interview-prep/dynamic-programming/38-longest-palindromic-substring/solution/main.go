package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive("cbbd"))
	fmt.Println("Memo:", solveMemo("cbbd"))
	fmt.Println("Tabulated:", solveTabulated("cbbd"))
	fmt.Println("Optimized:", solveOptimized("cbbd"))
}
