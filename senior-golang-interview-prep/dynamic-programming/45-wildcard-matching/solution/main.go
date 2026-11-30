package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive("abc", "a?*"))
	fmt.Println("Memo:", solveMemo("abc", "a?*"))
	fmt.Println("Tabulated:", solveTabulated("abc", "a?*"))
	fmt.Println("Optimized:", solveOptimized("abc", "a?*"))
}
