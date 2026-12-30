package main

import "fmt"

const n = 15
const stride = 2*n + 1

var steps = [...]int{1, -1, stride, -stride}
var board [stride * stride]int
var edges [2 * n]int
var best [1 << n]int

func subsets(size, mask, count int) {
	if size == 0 {
		best[mask] = max(best[mask], count)
		return
	}
	subsets(size-1, mask, count)
	subsets(size-1, mask|edges[size-1], count+1)
}

func walk(pos, index, size int) {
	if index == n {
		subsets(size, 0, 0)
		return
	}
	for _, step := range steps {
		dest := pos + step
		if board[dest] >= 0 {
			continue
		}
		next := size
		for _, delta := range steps {
			j := board[dest+delta]
			if j >= 0 && j < index-1 {
				edges[next] = 1<<j | 1<<index
				next++
			}
		}
		board[dest] = index
		walk(dest, index+1, next)
		board[dest] = -1
	}
}

func main() {
	for i := range board {
		board[i] = -1
	}
	start := len(board) / 2
	board[start] = 0
	// Choose the first turn. Its mirror gives the same edges.
	for i := 2; i < n; i++ {
		board[start+i-1] = i - 1
		turn := start + i - 1 + stride
		board[turn] = i
		walk(turn, i+1, 0)
		board[turn] = -1
	}
	// Propagate each feasible contact count to all supersets of its H mask.
	for bit := 1; bit < 1<<n; bit *= 2 {
		for mask := range best {
			if mask&bit != 0 {
				best[mask] = max(best[mask], best[mask^bit])
			}
		}
	}
	sum := 0
	for _, v := range best {
		sum += v
	}
	fmt.Printf("%.13f\n", float64(n-1)/4+float64(sum)/(1<<n))
}
