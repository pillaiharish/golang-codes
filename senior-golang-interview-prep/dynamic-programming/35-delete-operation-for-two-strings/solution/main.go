package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive("abc", "adc"))
	fmt.Println("Memo:", solveMemo("abc", "adc"))
	fmt.Println("Tabulated:", solveTabulated("abc", "adc"))
	fmt.Println("Optimized:", solveOptimized("abc", "adc"))
}
