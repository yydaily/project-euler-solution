package main

import (
	"fmt"
)

func choose(n, k int) int64 {
	c := int64(1)
	for i := 1; i <= k; i++ {
		c = c * int64(n-i+1) / int64(i)
	}
	return c
}

func solve() float64 {
	var weight [541]int64
	for s := 0; s <= 4; s++ {
		for r := 0; r <= 13; r++ {
			for d := 0; d <= 10; d++ {
				if s+r+d == 0 {
					continue
				}
				u := 540 - (10-d)*((4-s)*(13-r)+2)
				ways := choose(4, s) * choose(13, r) * choose(10, d)
				if (s+r+d)%2 == 0 {
					ways = -ways
				}
				weight[u] += ways
			}
		}
	}
	const scale = 1000000000000000
	var whole, fraction int64
	for u, w := range weight {
		x, k := 541*w, int64(u+1)
		whole += x / k
		fraction += x % k * scale / k
	}
	return float64(whole) + float64(fraction)/scale
}

func main() {
	fmt.Printf("%.8f\n", solve())
}
