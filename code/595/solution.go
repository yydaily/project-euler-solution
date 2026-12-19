package main

import (
	"fmt"
)

func solve(limit int) float64 {
	stay, expected := make([]float64, limit+1), make([]float64, limit+1)
	stay[1] = 1
	for n := 2; n <= limit; n++ {
		leave, future, weight := 0.0, 0.0, 1.0
		for j := n - 1; j >= 1; j-- {
			weight /= float64(n - j)
			prob := float64(j) * stay[j] * weight / float64(n)
			leave += prob
			future += prob * expected[j]
		}
		stay[n] = 1 - leave
		expected[n] = (1 - weight/float64(n) + future) / leave
	}
	return expected[limit]
}
func main() { fmt.Printf("%.8f\n", solve(52)) }
