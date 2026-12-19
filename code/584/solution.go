package main

import (
	"fmt"
)

type edge struct{ from, to, add int }

func solve(days, gap, group int) float64 {
	size := 1
	for i := 0; i < gap; i++ {
		size *= group
	}
	used, index := make([]int, size), make([]int, size)
	states := 0
	for s := 0; s < size; s++ {
		used[s] = used[s/group] + s%group
		if used[s] < group {
			index[s] = states
			states++
		}
	}
	var edges []edge
	for s := 0; s < size; s++ {
		for t := 0; t+used[s] < group; t++ {
			edges = append(edges, edge{index[s], index[(s*group+t)%size], t})
		}
	}
	width := days*(group-1)/(gap+1) + 1
	weight := make([][]float64, group)
	for t := range weight {
		weight[t] = make([]float64, width)
		for k := range weight[t] {
			if t == 0 {
				weight[t][k] = 1
			} else {
				weight[t][k] = weight[t-1][k] * float64(k+t) / float64(t*days)
			}
		}
	}
	current, next := make([]float64, states*width), make([]float64, states*width)
	total := 0.0
	for start := 0; start < states; start++ {
		clear(current)
		current[start*width] = 1
		for day := 0; day < days; day++ {
			clear(next)
			for _, e := range edges {
				i, j, t := e.from*width, e.to*width, e.add
				for k := 0; k+t < width; k++ {
					next[j+k+t] += current[i+k] * weight[t][k]
				}
			}
			current, next = next, current
		}
		for k := 0; k < width; k++ {
			total += current[start*width+k]
		}
	}
	return total
}
func main() { fmt.Printf("%.8f\n", solve(365, 7, 4)) }
