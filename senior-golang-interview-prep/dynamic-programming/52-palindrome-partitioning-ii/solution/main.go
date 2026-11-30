package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive("aab"))
	fmt.Println("Memo:", solveMemo("aab"))
	fmt.Println("Tabulated:", solveTabulated("aab"))
	fmt.Println("Optimized:", solveOptimized("aab"))
}
