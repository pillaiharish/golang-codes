package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive("cat", "cut"))
	fmt.Println("Memo:", solveMemo("cat", "cut"))
	fmt.Println("Tabulated:", solveTabulated("cat", "cut"))
	fmt.Println("Optimized:", solveOptimized("cat", "cut"))
}
