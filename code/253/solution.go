package main

import "fmt"

func main() {
	// Each run is an ordered block of already placed pieces.
	var dp [41][41]float64
	dp[0][0] = 1
	for i := 0; i < 40; i++ {
		var next [41][41]float64
		for r := 0; r <= i; r++ {
			for m := r; m <= i; m++ {
				w := dp[r][m]
				next[r+1][max(m, r+1)] += float64(r+1) * w
				next[r][m] += float64(2*r) * w
				if r > 1 {
					next[r-1][m] += float64(r-1) * w
				}
			}
		}
		dp = next
	}
	var sum, count float64
	for m := 1; m <= 40; m++ {
		sum += float64(m) * dp[1][m]
		count += dp[1][m]
	}
	fmt.Printf("%.6f\n", sum/count)
}
