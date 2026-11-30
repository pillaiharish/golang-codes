package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive("111"))
	fmt.Println("Memo:", solveMemo("111"))
	fmt.Println("Tabulated:", solveTabulated("111"))
	fmt.Println("Optimized:", solveOptimized("111"))
}
