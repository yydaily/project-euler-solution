package main

import (
	"fmt"
	"math/bits"
)

func main() {
	const limit = 40_000_000
	const half = limit / 2
	// Only the lower half can be used when computing another prime's weight.
	weight := make([]uint16, half/2)
	composite := make([]bool, half/2)
	for p := 3; p*p < limit; p += 2 {
		if weight[p/2] != 0 {
			continue
		}
		n := p * p
		for ; n < half; n += 2 * p {
			weight[n/2] = uint16(p)
		}
		for ; n < limit; n += 2 * p {
			composite[(n-half)/2] = true
		}
	}
	var total int64
	for n := 3; n < limit; n += 2 {
		if n < half {
			p := int(weight[n/2])
			if p != 0 {
				weight[n/2] = weight[p/2] + weight[n/p/2]
				continue
			}
		} else if composite[(n-half)/2] {
			continue
		}

		a := bits.TrailingZeros(uint(n - 1))
		odd := (n - 1) >> a
		value := uint16(a) + weight[odd/2]
		if n < half {
			weight[n/2] = value
		}
		if value+2 == 25 {
			total += int64(n)
		}
	}
	fmt.Println(total)
}
