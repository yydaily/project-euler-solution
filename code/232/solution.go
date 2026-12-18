package main

import (
	"fmt"
	"math"
)

func winProbability(target int) float64 {
	// Rows are points still needed by Player 1. Player 2 moves next.
	prev, row := make([]float64, target+1), make([]float64, target+1)
	for a := 1; a <= target; a++ {
		for b := 1; b <= target; b++ {
			best := 0.0
			for gain := 1; ; gain *= 2 {
				// Eliminate the self-loop where neither player scores.
				success := 2.0
				if gain < b {
					success = row[b-gain] + prev[b-gain]
				}
				odds := float64(2*gain - 1)
				best = math.Max(best, (success+odds*prev[b])/(odds+2))
				if gain >= b {
					break
				}
			}
			row[b] = best
		}
		prev, row = row, prev
	}
	// Player 1 takes the opening toss.
	return (prev[target] + row[target]) / 2
}

func main() { fmt.Printf("%.8f\n", winProbability(100)) }
