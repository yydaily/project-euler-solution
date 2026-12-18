package main

import (
	"fmt"
	"math/bits"
)

func main() {
	const limit = 40_000_000
	// Index i represents 2*i+1. Store any odd prime divisor of each composite.
	weight := make([]uint16, limit/2)
	for p := 3; p*p < limit; p += 2 {
		if weight[p/2] != 0 {
			continue
		}
		for n := p * p; n < limit; n += 2 * p {
			weight[n/2] = uint16(p)
		}
	}
	var total int64
	for n := 3; n < limit; n += 2 {
		p := int(weight[n/2])
		if p != 0 {
			// Both smaller entries already hold additive weights.
			weight[n/2] = weight[p/2] + weight[n/p/2]
		} else {
			a := bits.TrailingZeros(uint(n - 1))
			odd := (n - 1) >> a
			weight[n/2] = uint16(a) + weight[odd/2]
			if weight[n/2]+2 == 25 {
				total += int64(n)
			}
		}
	}
	fmt.Println(total)
}
