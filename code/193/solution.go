package main

import (
	"fmt"
	"math"
)

func main() {
	const n int64 = (1 << 50) - 1
	const cutoff = 1 << 20
	// Unvisited entries are 2. Replace mu(d) by M(d) after sieving its multiples.
	prefix := make([]int32, cutoff+1)
	prefix[1] = 1
	for d := 2; d <= cutoff; d++ {
		prefix[d] = 2
	}
	var primes []int
	total := n
	for d := 2; d <= cutoff; d++ {
		mu := prefix[d]
		if mu == 2 {
			primes = append(primes, d)
			mu = -1
		}
		for _, p := range primes {
			k := int64(d) * int64(p)
			if k > cutoff {
				break
			}
			if d%p == 0 {
				prefix[k] = 0
				break
			}
			prefix[k] = -mu
		}
		if mu != 0 {
			total += int64(mu) * (n / (int64(d) * int64(d)))
		}
		prefix[d] = prefix[d-1] + mu
	}

	// large[i] = M(floor(sqrt(n/i))), where M is the prefix sum of mu.
	last := int(n / (cutoff + 1) / (cutoff + 1))
	large := make([]int64, last+1)
	for i := last; i >= 1; i-- {
		x := int(math.Sqrt(float64(n / int64(i))))
		r := int(math.Sqrt(float64(x)))
		// Split d*j <= x at r and remove the overlap of the two strips.
		value := int64(1-x) + int64(r)*int64(prefix[r])
		for j := 2; j <= r; j++ {
			q := x / j
			var subtotal int64
			if q <= cutoff {
				subtotal = int64(prefix[q])
			} else {
				subtotal = large[i*j*j]
			}
			value -= subtotal + int64(q)*int64(prefix[j]-prefix[j-1])
		}
		large[i] = value
		total += value - int64(prefix[cutoff])
	}
	fmt.Println(total)
}
