package main

import (
	"fmt"
	"math"
)

const mod int64 = 500500507

func solve(count int) int64 {
	limit := 16 * count
	root := int(math.Sqrt(float64(limit)))
	excluded := make([]bool, limit+1)
	for p := 2; p <= root; p++ {
		if excluded[p] {
			continue
		}
		for j := p * p; j <= limit; j += p {
			excluded[j] = true
		}
	}
	// Visit primes in reverse so newly marked powers are never used as bases.
	for p := root; p >= 2; p-- {
		if excluded[p] {
			continue
		}
		for power := int64(p) * int64(p); power <= int64(limit); power *= power {
			excluded[power] = false
		}
	}
	result := int64(1)
	for i := 2; i <= limit; i++ {
		if excluded[i] {
			continue
		}
		result = result * int64(i) % mod
		count--
		if count == 0 {
			return result
		}
	}
	panic("sieve bound too small")
}
func main() { fmt.Println(solve(500500)) }
