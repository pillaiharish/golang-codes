package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive("gogo", []string{"go"}))
	fmt.Println("Memo:", solveMemo("gogo", []string{"go"}))
	fmt.Println("Tabulated:", solveTabulated("gogo", []string{"go"}))
	fmt.Println("Optimized:", solveOptimized("gogo", []string{"go"}))
}
