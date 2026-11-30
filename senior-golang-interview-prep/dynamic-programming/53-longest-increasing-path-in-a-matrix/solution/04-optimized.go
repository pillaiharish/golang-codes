package main

func solveOptimized(matrix [][]int) int {
	rows, cols := len(matrix), len(matrix[0])
	degree := make([][]int, rows)
	queue := make([]cell, 0, rows*cols)
	for row := 0; row < rows; row++ {
		degree[row] = make([]int, cols)
		for col := 0; col < cols; col++ {
			for _, d := range directions {
				nr, nc := row+d[0], col+d[1]
				if inside(nr, nc, rows, cols) && matrix[nr][nc] > matrix[row][col] {
					degree[row][col]++
				}
			}
			if degree[row][col] == 0 {
				queue = append(queue, cell{row, col})
			}
		}
	}
	head, layers := 0, 0
	for head < len(queue) {
		end := len(queue)
		layers++
		for head < end {
			value := queue[head]
			head++
			for _, d := range directions {
				nr, nc := value.row+d[0], value.col+d[1]
				if inside(nr, nc, rows, cols) && matrix[nr][nc] < matrix[value.row][value.col] {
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
