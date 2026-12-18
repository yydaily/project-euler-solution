package main

import (
	"fmt"
	"math"
)

func main() {
	const limit, block = 64_000_000, 1 << 18
	var primes []int
	for p := 2; p*p < limit; p++ {
		prime := true
		for _, q := range primes {
			if q*q > p {
				break
			}
			if p%q == 0 {
				prime = false
				break
			}
		}
		if prime {
			primes = append(primes, p)
		}
	}
	var total int64
	remaining := make([]int, block)
	sigma := make([]int64, block)
	for low := 1; low < limit; low += block {
		size := min(block, limit-low)
		for i := 0; i < size; i++ {
			remaining[i] = low + i
			sigma[i] = 1
		}
		for _, p := range primes {
			if p*p >= low+size {
				break
			}
			for i := (p - low%p) % p; i < size; i += p {
				factor := int64(1)
				for {
					remaining[i] /= p
					factor = factor*int64(p*p) + 1
					if remaining[i]%p != 0 {
						break
					}
				}
				sigma[i] *= factor
			}
		}
		for i := 0; i < size; i++ {
			// A remaining prime can only occur to the first power.
			q := int64(remaining[i])
			if q > 1 {
				sigma[i] *= 1 + q*q
			}
			root := int64(math.Round(math.Sqrt(float64(sigma[i]))))
			if root*root == sigma[i] {
				total += int64(low + i)
			}
		}
	}
	fmt.Println(total)
}
