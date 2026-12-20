package main

import (
	"fmt"
	"math"
)

func solve(n int64) int64 {
	const mod = 1000000007
	bound := int64(math.Sqrt(float64(n)))
	jordan := make([]int64, bound+1)
	for d := int64(1); d <= bound; d++ {
		jordan[d] = d * d
	}
	for p := int64(2); p <= bound; p++ {
		square := p * p
		if jordan[p] != square {
			continue
		}
		for j := p; j <= bound; j += p {
			jordan[j] -= jordan[j] / square
		}
	}
	var total int64
	for d := int64(1); d <= bound; d++ {
		total += jordan[d] * (n / (d * d)) % mod
	}
	return total % mod
}
func main() { fmt.Println(solve(100_000_000_000_000)) }
