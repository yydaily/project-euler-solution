package main

import (
	"fmt"
)

func choose(n, k int) int {
	result := 1
	for i := 1; i <= k; i++ {
		result = result * (n - i + 1) / i
	}
	return result
}
func solve() float64 {
	var poly [43]float64
	poly[0] = 1
	ans := 0.0
	for k := 0; k <= 13; k++ {
		probability, factor := 0.0, 1.0
		for j := 0; j <= 3*k; j++ {
			probability += poly[j] * factor
			factor /= float64(52 - j)
		}
		weight := 0
		for _, p := range []int{2, 3, 5, 7, 11, 13} {
			b := 13 - p
			if b <= k {
				if (k-b)%2 == 0 {
					weight += choose(k, b)
				} else {
					weight -= choose(k, b)
				}
			}
		}
		ans += float64(weight*choose(13, k)) * probability
		var next [43]float64
		for j := 0; j <= 3*k; j++ {
			next[j+1] += 12 * poly[j]
			next[j+2] -= 36 * poly[j]
			next[j+3] += 24 * poly[j]
		}
		poly = next
	}
	return ans
}
func main() { fmt.Printf("%.10f\n", solve()) }
