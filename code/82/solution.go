package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	file, err := os.Open("in")
	if err != nil {
		file, err = os.Open("code/82/in")
	}
	if err != nil {
		panic(err)
	}
	defer file.Close()
	input := bufio.NewReader(file)
	var n int
	if _, err := fmt.Fscan(input, &n); err != nil {
		panic(err)
	}
	grid := make([][]int, n)
	for r := range grid {
		grid[r] = make([]int, n)
		for c := range grid[r] {
			if _, err := fmt.Fscan(input, &grid[r][c]); err != nil {
				panic(err)
			}
		}
	}

	fmt.Println(minPath(grid))
}

func minPath(grid [][]int) int {
	n := len(grid)
	best := make([]int, n)
	for r := range grid {
		best[r] = grid[r][0]
	}
	for c := 1; c < n; c++ {
		// Enter from the left or move down, then allow upward paths.
		best[0] += grid[0][c]
		for r := 1; r < n; r++ {
			best[r] = grid[r][c] + min(best[r], best[r-1])
		}
		for r := n - 2; r >= 0; r-- {
			best[r] = min(best[r], best[r+1]+grid[r][c])
		}
	}
	answer := best[0]
	for _, cost := range best {
		answer = min(answer, cost)
	}
	return answer
}
