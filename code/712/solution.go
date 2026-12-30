package main

import (
	"fmt"
	"math"
)

func solve(n int64) int64 {
	const mod = 1000000007
	r := int64(math.Sqrt(float64(n)))
	small, large := make([]int64, r+1), make([]int64, r+1)
	for i := int64(1); i <= r; i++ {
		small[i] = i - 1
		large[i] = n/i - 1
	}
	var total int64
	for p := int64(2); p <= r; p++ {
		before := small[p-1]
		if small[p] == before {
			continue
		}
		for q := n / p; q > 0; q /= p {
			total += q % mod * ((n - q) % mod) % mod
		}
		end := min(r, n/(p*p))
		split := min(end, r/p)
		for i := int64(1); i <= split; i++ {
			large[i] -= large[i*p] - before
		}
		// For large i, update each block with the same quotient together.
		quotient := n / p
		stop := min(end, int64(2*math.Sqrt(float64(quotient))))
		for i := split + 1; i <= stop; i++ {
			large[i] -= small[quotient/i] - before
		}
		for i := stop + 1; i <= end; {
			k := quotient / i
			last := min(end, quotient/k)
			delta := small[k] - before
			for ; i <= last; i++ {
				large[i] -= delta
			}
		}
		high := r
		for k := r / p; k >= p; k-- {
			delta := small[k] - before
			for j := k * p; j <= high; j++ {
				small[j] -= delta
			}
			high = k*p - 1
		}
	}
	previous := small[r]
	for i := r; i >= 1; i-- {
		total += (large[i] - previous) % mod * i % mod * ((n - i) % mod) % mod
		previous = large[i]
	}
	return 2 * total % mod
}
func main() { fmt.Println(solve(1_000_000_000_000)) }
