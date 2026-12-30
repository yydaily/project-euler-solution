package main

import (
	"fmt"
	"math"
)

func solve(n int64) int64 {
	if n < 3 {
		return (n + 1) / 2
	}

	// small[j] stores the totient sum over the first j odd numbers.
	limit := int64(math.Pow(float64(n), 2.0/3))
	size := (limit + 1) / 2
	small := make([]int64, size+1)
	for j := int64(1); j <= size; j++ {
		small[j] = 2*j - 1
	}
	for p := int64(3); p <= limit; p += 2 {
		if small[(p+1)/2] != p {
			continue
		}
		for j := (p + 1) / 2; j <= size; j += p {
			small[j] -= small[j] / p
		}
	}
	for j := int64(1); j <= size; j++ {
		small[j] += small[j-1]
	}

	// large[i] = G(floor(n/i)). Only odd i are reached from i=1.
	last := n / (limit + 1)
	large := make([]int64, last+1)
	if last%2 == 0 {
		last--
	}
	for i := last; i > 0; i -= 2 {
		x := n / i
		odds := (x + 1) / 2
		total := odds * odds
		for d := int64(3); d <= x; {
			q := x / d
			count := (x/q-d)/2 + 1
			var subtotal int64
			if q <= limit {
				subtotal = small[(q+1)/2]
			} else {
				subtotal = large[i*d]
			}
			total -= count * subtotal
			d += 2 * count
		}
		large[i] = total
	}
	return large[1]
}
func main() { fmt.Println(solve(500000000)) }
