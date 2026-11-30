package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive("aaaa", "aa"))
	fmt.Println("Memo:", solveMemo("aaaa", "aa"))
	fmt.Println("Tabulated:", solveTabulated("aaaa", "aa"))
	fmt.Println("Optimized:", solveOptimized("aaaa", "aa"))
}
