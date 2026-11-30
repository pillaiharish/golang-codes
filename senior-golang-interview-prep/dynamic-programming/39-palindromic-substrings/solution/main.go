package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive("aaa"))
	fmt.Println("Memo:", solveMemo("aaa"))
	fmt.Println("Tabulated:", solveTabulated("aaa"))
	fmt.Println("Optimized:", solveOptimized("aaa"))
}
