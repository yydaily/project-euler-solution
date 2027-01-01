package main

import (
	"fmt"
	"math"
)

func solve(scale int) float64 {
	n := 36 * scale
	slope, cost := make([]float64, 1024), make([]float64, 1024)
	head, tail := 0, 0
	slope[0] = 1
	for i := 1; i <= n; i++ {
		x := float64(i) / float64(scale)
		for head < tail && cost[head+1]-cost[head] <= x*(slope[head]-slope[head+1]) {
			head++
		}
		value := cost[head] + x*slope[head]
		s := math.Exp(-x)
		for head < tail {
			a := (value - cost[tail]) * (slope[tail-1] - slope[tail])
			b := (cost[tail] - cost[tail-1]) * (slope[tail] - s)
			if a > b {
				break
			}
			tail--
		}
		if tail+1 == len(slope) {
			if head >= len(slope)/2 {
				copy(slope, slope[head:])
				copy(cost, cost[head:])
				tail -= head
				head = 0
			} else {
				slope = append(slope, make([]float64, len(slope))...)
				cost = append(cost, make([]float64, len(cost))...)
			}
		}
		tail++
		slope[tail], cost[tail] = s, value
	}
	return cost[tail]
}

func main() {
	fmt.Printf("%.9f\n", solve(100000))
}
