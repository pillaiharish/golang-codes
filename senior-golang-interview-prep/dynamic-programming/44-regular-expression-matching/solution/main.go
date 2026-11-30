package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive("aaa", "a*"))
	fmt.Println("Memo:", solveMemo("aaa", "a*"))
	fmt.Println("Tabulated:", solveTabulated("aaa", "a*"))
	fmt.Println("Optimized:", solveOptimized("aaa", "a*"))
}
