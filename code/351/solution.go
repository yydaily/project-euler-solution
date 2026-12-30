package main

import (
	"fmt"
	"math"
)

func visible(n int64) int64 {
	if n < 2 {
		return n
	}
	// Sieve small totients, then turn them into prefix sums.
	bound := int64(math.Pow(float64(n), 2.0/3))
	small := make([]int64, bound+1)
	for k := range small {
		small[k] = int64(k)
	}
	for p := int64(2); p <= bound; p++ {
		if small[p] == p {
			for k := p; k <= bound; k += p {
				small[k] -= small[k] / p
			}
		}
	}
	for k := int64(2); k <= bound; k++ {
		small[k] += small[k-1]
	}

	// large[d] stores F(n / d). Each dependency d*left is already known.
	large := make([]int64, n/(bound+1)+1)
	for d := n / (bound + 1); d > 0; d-- {
		m := n / d
		total := m * (m + 1) / 2
		for left := int64(2); left <= m; {
			q := m / left
			right := m / q
			var value int64
			if q <= bound {
				value = small[q]
			} else {
				value = large[d*left]
			}
			total -= (right - left + 1) * value
			left = right + 1
		}
		large[d] = total
	}
	return large[1]
}

func main() {
	const n int64 = 100000000
	fmt.Println(6 * (n*(n+1)/2 - visible(n)))
}
