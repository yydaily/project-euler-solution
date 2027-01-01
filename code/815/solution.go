package main

import (
	"fmt"
)

func solve(n int) float64 {
	width := n + 1
	plane := width * width
	dp := make([]float64, plane*width)
	mean := 0.0
	for target := 1; target <= n; target++ {
		// a unseen values, b singles, c pairs, d triples.
		for a := 1; a <= n; a++ {
			// Only states with active < target <= active+a need evaluation.
			upper := min(n-a, target-1)
			for b := 0; b <= upper; b++ {
				for c := 0; c <= upper-b; c++ {
					first := max(0, target-a-b-c)
					for d := first; d <= upper-b-c; d++ {
						i := b*plane + c*width + d
						v := float64(4 * a)
						if b+c+d+1 < target {
							v *= dp[i+plane]
						}
						if b > 0 {
							v += float64(3*b) * dp[i-plane+width]
						}
						if c > 0 {
							v += float64(2*c) * dp[i-width+1]
						}
						if d > first {
							v += float64(d) * dp[i-1]
						}
						dp[i] = v / float64(4*a+3*b+2*c+d)
					}
				}
			}
		}
		mean += dp[0]
	}
	return mean
}

func main() {
	fmt.Printf("%.8f\n", solve(60))
}
