package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive("bbbab"))
	fmt.Println("Memo:", solveMemo("bbbab"))
	fmt.Println("Tabulated:", solveTabulated("bbbab"))
	fmt.Println("Optimized:", solveOptimized("bbbab"))
}
