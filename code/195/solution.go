package main

import (
	"fmt"
	"math"
)

func main() {
	const radius = 1053779
	limit := int(math.Sqrt(12 * radius * radius))
	root := int(math.Sqrt(float64(limit)))
	mu := make([]int, root+1)
	mu[1] = 1
	for d := 1; d <= root; d++ {
		for k := 2 * d; k <= root; k += d {
			mu[k] -= mu[d]
		}
	}

	// Apply inclusion-exclusion to the common divisor d of u = d*i, v = d*j.
	var total int64
	for d := 1; d <= root; d++ {
		if mu[d] == 0 {
			continue
		}
		bound := limit / (d * d)
		var subtotal int64
		for i := 1; i*i <= bound; i++ {
			maximum := bound / i
			for lo := i + 1; lo <= maximum; {
				// All j in this block allow the same upper bound on the scale.
				q := maximum / lo
				hi := maximum / q
				size := hi - lo + 1
				same := size
				if d%3 != 0 {
					same = (hi-i)/3 - (lo-1-i)/3
				}
				subtotal += int64(same*q + (size-same)*(q/3))
				lo = hi + 1
			}
		}
		total += int64(mu[d]) * subtotal
	}
	fmt.Println(total)
}
