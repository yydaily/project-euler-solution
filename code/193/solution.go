package main

import (
	"fmt"
	"math"
)

func main() {
	const n int64 = (1 << 50) - 1
	const cutoff = 1 << 20
	prefix := make([]int32, cutoff+1)
	prefix[1] = 1
	// Sum of mu over the divisors of any integer > 1 is zero.
	for d := 1; d <= cutoff/2; d++ {
		if prefix[d] == 0 {
			continue
		}
		for k := 2 * d; k <= cutoff; k += d {
			prefix[k] -= prefix[d]
		}
	}

	var total int64
	for d := 1; d <= cutoff; d++ {
		total += int64(prefix[d]) * (n / (int64(d) * int64(d)))
		prefix[d] += prefix[d-1]
	}

	// large[i] = M(floor(sqrt(n/i))), where M is the prefix sum of mu.
	last := int(n / (cutoff + 1) / (cutoff + 1))
	large := make([]int64, last+1)
	for i := last; i >= 1; i-- {
		x := int(math.Sqrt(float64(n / int64(i))))
		value := int64(1)
		for j := 2; j <= x; {
			q := x / j
			end := x / q
			var subtotal int64
			if q <= cutoff {
				subtotal = int64(prefix[q])
			} else {
				subtotal = large[i*j*j]
			}
			value -= int64(end-j+1) * subtotal
			j = end + 1
		}
		large[i] = value
		total += value - int64(prefix[cutoff])
	}
	fmt.Println(total)
}
