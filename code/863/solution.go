package main

import (
	"fmt"
	"math"
)

func rolls(n int) float64 {
	var five, six [32]int64
	five[0], six[0] = 1, 1
	for i := 1; i < 32; i++ {
		five[i] = five[i-1] * 5 % int64(n)
		six[i] = six[i-1] * 6 % int64(n)
	}
	var cost [33]float64
	for t := 31; t >= 0; t-- {
		for i := 0; i <= t; i++ {
			x := five[i] * six[t-i] % int64(n)
			cost[i] = float64(x) + math.Min(cost[i+1]/5, cost[i]/6)
		}
	}
	return cost[0]
}

func solve(limit int) string {
	total := 0.0
	for n := 2; n <= limit; n++ {
		total += rolls(n)
	}
	return fmt.Sprintf("%.6f", total)
}

func main() {
	fmt.Println(solve(1000))
}
