package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive([]string{"11", "11"}))
	fmt.Println("Memo:", solveMemo([]string{"11", "11"}))
	fmt.Println("Tabulated:", solveTabulated([]string{"11", "11"}))
	fmt.Println("Optimized:", solveOptimized([]string{"11", "11"}))
}
