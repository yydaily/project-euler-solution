package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"math"
	"os"
)

func main() {
	file, err := os.Open("in")
	if err != nil {
		file, err = os.Open("code/83/in")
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

type state struct{ cost, row, col int }
type minHeap []state

func (h minHeap) Len() int           { return len(h) }
func (h minHeap) Less(i, j int) bool { return h[i].cost < h[j].cost }
func (h minHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *minHeap) Push(x any)        { *h = append(*h, x.(state)) }
func (h *minHeap) Pop() any {
	last := len(*h) - 1
	item := (*h)[last]
	*h = (*h)[:last]
	return item
}

func minPath(grid [][]int) int {
	n := len(grid)
	best := make([][]int, n)
	for r := range best {
		best[r] = make([]int, n)
		for c := range best[r] {
			best[r][c] = math.MaxInt
		}
	}
	best[0][0] = grid[0][0]
	queue := &minHeap{{best[0][0], 0, 0}}
	step := [...]int{-1, 0, 1, 0, -1}
	for queue.Len() > 0 {
		current := heap.Pop(queue).(state)
		r, c := current.row, current.col
		if current.cost != best[r][c] {
			continue
		}
		if r == n-1 && c == n-1 {
			return current.cost
		}
		for i := 0; i < 4; i++ {
			x, y := r+step[i], c+step[i+1]
			if x < 0 || x >= n || y < 0 || y >= n {
				continue
			}
			candidate := current.cost + grid[x][y]
			if candidate < best[x][y] {
				best[x][y] = candidate
				heap.Push(queue, state{candidate, x, y})
			}
		}
	}
	panic("destination unreachable")
}
