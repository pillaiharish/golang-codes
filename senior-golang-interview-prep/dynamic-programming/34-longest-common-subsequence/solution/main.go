package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive("abc", "ac"))
	fmt.Println("Memo:", solveMemo("abc", "ac"))
	fmt.Println("Tabulated:", solveTabulated("abc", "ac"))
	fmt.Println("Optimized:", solveOptimized("abc", "ac"))
}
