package main

import (
	"fmt"
	"sort"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

var directions = [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

func inside(r, c, m, n int) bool { return r >= 0 && r < m && c >= 0 && c < n }
func topDown(matrix [][]int, cached bool) int {
	m, n := len(matrix), len(matrix[0])
	var memo map[[2]int]int
	if cached {
		memo = make(map[[2]int]int)
	}
	var visit func(int, int) int
	visit = func(r, c int) int {
		key := [2]int{r, c}
		if v, ok := memo[key]; ok {
			return v
		}
		best := 1
		for _, d := range directions {
			nr, nc := r+d[0], c+d[1]
			if inside(nr, nc, m, n) && matrix[nr][nc] > matrix[r][c] {
				best = maxInt(best, 1+visit(nr, nc))
			}
		}
		if cached {
			memo[key] = best
		}
		return best
	}
	answer := 0
	for r := 0; r < m; r++ {
		for c := 0; c < n; c++ {
			answer = maxInt(answer, visit(r, c))
		}
	}
	return answer
}
func solveRecursive(matrix [][]int) int { return topDown(matrix, false) }
func solveMemo(matrix [][]int) int      { return topDown(matrix, true) }

type cell struct{ r, c int }

func solveTabulated(matrix [][]int) int {
	m, n := len(matrix), len(matrix[0])
	cells := make([]cell, 0, m*n)
	dp := make([][]int, m)
	for r := 0; r < m; r++ {
		dp[r] = make([]int, n)
		for c := 0; c < n; c++ {
			cells = append(cells, cell{r, c})
		}
	}
	sort.Slice(cells, func(i, j int) bool { a, b := cells[i], cells[j]; return matrix[a.r][a.c] > matrix[b.r][b.c] })
	answer := 0
	for _, x := range cells {
		dp[x.r][x.c] = 1
		for _, d := range directions {
			nr, nc := x.r+d[0], x.c+d[1]
			if inside(nr, nc, m, n) && matrix[nr][nc] > matrix[x.r][x.c] {
				dp[x.r][x.c] = maxInt(dp[x.r][x.c], 1+dp[nr][nc])
			}
		}
		answer = maxInt(answer, dp[x.r][x.c])
	}
	return answer
}
func solveOptimized(matrix [][]int) int {
	m, n := len(matrix), len(matrix[0])
	degree := make([][]int, m)
	queue := make([]cell, 0, m*n)
	for r := 0; r < m; r++ {
		degree[r] = make([]int, n)
		for c := 0; c < n; c++ {
			for _, d := range directions {
				nr, nc := r+d[0], c+d[1]
				if inside(nr, nc, m, n) && matrix[nr][nc] > matrix[r][c] {
					degree[r][c]++
				}
			}
			if degree[r][c] == 0 {
				queue = append(queue, cell{r, c})
			}
		}
	}
	head, layers := 0, 0
	for head < len(queue) {
		end := len(queue)
		layers++
		for head < end {
			x := queue[head]
			head++
			for _, d := range directions {
				nr, nc := x.r+d[0], x.c+d[1]
				if inside(nr, nc, m, n) && matrix[nr][nc] < matrix[x.r][x.c] {
					degree[nr][nc]--
					if degree[nr][nc] == 0 {
						queue = append(queue, cell{nr, nc})
					}
				}
			}
		}
	}
	return layers
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func main() {
	fmt.Printf("Recursive: %v\n", solveRecursive([][]int{{1, 2}, {4, 3}}))
	fmt.Printf("Memo: %v\n", solveMemo([][]int{{1, 2}, {4, 3}}))
	fmt.Printf("Tabulated: %v\n", solveTabulated([][]int{{1, 2}, {4, 3}}))
	fmt.Printf("Optimized: %v\n", solveOptimized([][]int{{1, 2}, {4, 3}}))
}
