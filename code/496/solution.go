package main

import (
	"fmt"
	"math"
)

func unrestricted(n int64) int64 {
	var total int64
	for y := int64(2); y*y <= n; y++ {
		limit := n / y
		end := min(2*y-1, limit)
		for x := y + 1; x <= end; {
			// All x in this interval allow the same range of scale factors.
			q := limit / x
			last := min(end, limit/q)
			sum := (x + last) * (last - x + 1) / 2
			total += y * sum * (q * (q + 1) / 2)
			x = last + 1
		}
	}
	return total
}
func solve(n int64) int64 {
	limit := int64(math.Sqrt(float64(n / 6)))
	mu := make([]int64, limit+1)
	mu[1] = 1
	var total int64
	for d := int64(1); d <= limit; d++ {
		if mu[d] == 0 {
			continue
		}
		for j := 2 * d; j <= limit; j += d {
			mu[j] -= mu[d]
		}
		total += mu[d] * d * d * unrestricted(n/(d*d))
	}
	return total
}
func main() { fmt.Println(solve(1000000000)) }
