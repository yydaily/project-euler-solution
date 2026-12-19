package main

import (
	"fmt"
	"math"
)

func unrestricted(x int64) int64 {
	split := int64(math.Cbrt(float64(x)))
	var total int64
	for b := int64(2); b <= split; b++ {
		m := x / b
		for c := b + 1; c < 2*b; c++ {
			total += m / c
		}
	}
	last := x / ((split + 1) * (split + 1))
	for k := int64(1); k <= last; k++ {
		m := x / k
		full := int64(math.Sqrt(float64(m / 2)))
		if full < split {
			full = split
		}
		total += (full - split) * (full + split - 1) / 2
		for b := full + 1; b*b <= m; b++ {
			total += m/b - b
		}
	}
	return total
}

func main() {
	const limit int64 = 1000000000000
	bound := int64(math.Sqrt(float64(limit / 6)))
	mu := make([]int64, bound+1)
	mu[1] = 1
	for i := int64(1); i <= bound; i++ {
		if mu[i] != 0 {
			for j := 2 * i; j <= bound; j += i {
				mu[j] -= mu[i]
			}
		}
	}
	var total int64
	for d := int64(1); d <= bound; d++ {
		if mu[d] != 0 {
			total += mu[d] * unrestricted(limit/d/d)
		}
	}
	fmt.Println(total)
}
