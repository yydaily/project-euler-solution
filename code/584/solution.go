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
	width := days * (group - 1) / (gap + 1)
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
	// Fix the first person's birthday on day one. Count only the others.
	total := 1.0
	for s := 0; s < size; s++ {
		if used[s] >= group-1 {
			continue
		}
		start := index[s]
		clear(current)
		for t := 1; t+used[s] < group && t <= width; t++ {
			j := index[(s*group+t)%size]
			current[j*width+t-1] = weight[t-1][0]
		}
		for day := 1; day < days; day++ {
			limit := min(width, (day/(gap+1)+1)*(group-1))
			clear(next)
			for _, e := range edges {
				i, j, t := e.from*width, e.to*width, e.add
				for k := 0; k+t < limit; k++ {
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
