package main

import (
	"fmt"
	"math"
)

func choose(n, k int) float64 {
	value := 1.0
	for i := 1; i <= k; i++ {
		value *= float64(n-i+1) / float64(i)
	}
	return value
}

func solve(n int) string {
	const horizon = 1000
	var scale [horizon + 1]float64
	var shift [horizon]int
	scale[0] = 1
	for t := 0; t < horizon; t++ {
		r := scale[t] / 2
		if r < 1.0/3 {
			shift[t] = 1
			r *= 3
		}
		scale[t+1] = r
	}
	score := float64(40 * n)
	for f := 1; f <= n; f++ {
		for u := 1; u <= n; u++ {
			odds := float64(u) / float64(f)
			var loss [2][21]float64
			for t := horizon; t >= 0; t-- {
				r := odds * scale[t] / 59049
				for i := 0; i <= 20; i++ {
					best := 70 * math.Min(1, r)
					if t < horizon && i > 0 && i < 20 {
						j, next := i-shift[t], (t+1)%2
						best = math.Min(best, 1+r+(loss[next][j]+loss[next][j+1])/2)
					}
					loss[t%2][i] = best
					r *= 3
				}
			}
			weight := choose(n, f) * choose(n, u) / choose(2*n, f+u)
			score -= weight * loss[0][10] / (1 + odds)
		}
	}
	return fmt.Sprintf("%.6f", score)
}

func main() {
	fmt.Println(solve(50))
}
