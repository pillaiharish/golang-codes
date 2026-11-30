package main

var directions = [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

type cell struct{ row, col int }

func inside(row, col, rows, cols int) bool { return row >= 0 && row < rows && col >= 0 && col < cols }

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
