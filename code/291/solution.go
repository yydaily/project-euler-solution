package main

import (
	"fmt"
	"math"
)

func power(base int64, exponent int, p int64) int64 {
	result := int64(1)
	for exponent > 0 {
		if exponent%2 == 1 {
			result = result * base % p
		}
		base = base * base % p
		exponent /= 2
	}
	return result
}

func countPrimes(limit int64) int {
	last := (int(math.Sqrt(float64(2*limit-3))) - 1) / 2
	bound := int(math.Sqrt(float64(limit - 1)))
	composite, excluded := make([]bool, bound/2+1), make([]bool, last+1)
	for p := 3; p*p <= bound; p += 2 {
		if !composite[p/2] {
			for j := p * p; j <= bound; j += 2 * p {
				composite[j/2] = true
			}
		}
	}
	count := last
	for p := 5; p <= bound; p += 4 {
		if composite[p/2] {
			continue
		}
		root := 1
		for base := int64(2); root == 1 || root == p-1; base++ {
			root = int(power(base, (p-1)/4, int64(p)))
		}
		// Solve 2*n + 1 = +/- root modulo p. Keep the prime itself.
		if root%2 == 0 {
			root += p
		}
		first := (root - 1) / 2
		for _, start := range []int{first, p - 1 - first} {
			if 2*int64(start)*int64(start+1)+1 == int64(p) {
				start += p
			}
			for i := start; i <= last; i += p {
				if !excluded[i] {
					excluded[i] = true
					count--
				}
			}
		}
	}
	return count
}

func main() { fmt.Println(countPrimes(5000000000000000)) }
