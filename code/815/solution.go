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
		for a := 0; a <= n; a++ {
			for b := 0; b <= n-a; b++ {
				for c := 0; c <= n-a-b; c++ {
					for d := 0; d <= n-a-b-c; d++ {
						i, active := b*plane+c*width+d, b+c+d
						if active >= target {
							dp[i] = 1
						} else if active+a < target {
							dp[i] = 0
						} else {
							v := float64(4*a) * dp[i+plane]
							if b > 0 {
								v += float64(3*b) * dp[i-plane+width]
							}
							if c > 0 {
								v += float64(2*c) * dp[i-width+1]
							}
							if d > 0 {
								v += float64(d) * dp[i-1]
							}
							dp[i] = v / float64(4*a+3*b+2*c+d)
						}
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
