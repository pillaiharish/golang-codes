package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive("ace", "abcde"))
	fmt.Println("Memo:", solveMemo("ace", "abcde"))
	fmt.Println("Tabulated:", solveTabulated("ace", "abcde"))
	fmt.Println("Optimized:", solveOptimized("ace", "abcde"))
}
