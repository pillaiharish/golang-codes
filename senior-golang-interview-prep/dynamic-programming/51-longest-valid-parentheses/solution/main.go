package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive("()(())"))
	fmt.Println("Memo:", solveMemo("()(())"))
	fmt.Println("Tabulated:", solveTabulated("()(())"))
	fmt.Println("Optimized:", solveOptimized("()(())"))
}
