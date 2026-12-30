package main

import (
	"fmt"
	"math"
)

const mod = 100000000

func solve(n int64) int64 {
	// Handle k <= root directly and count the remaining quotients by layers.
	root := int64(math.Sqrt(float64(n)))
	total, q := int64(0), n
	for k := int64(1); k <= root; k++ {
		following := n / (k + 1)
		total += (q%mod)*((following+1)%mod) + 2*k*(q-root)
		total %= mod
		q = following
	}
	total = (total - q*(q+1)/2%mod + mod) % mod

	// Count ordered triples with product <= n by inclusion-exclusion.
	c := int64(1)
	for (c+1)*(c+1)*(c+1) <= n {
		c++
	}
	triples := c * c * c
	for i := int64(1); i <= c; i++ {
		x := n / i
		r := int64(math.Sqrt(float64(x)))
		// Symmetry pairs (i,j) and (j,i) in the c by c square.
		pairs := x / i
		for j := i + 1; j <= r; j++ {
			pairs += 2 * (x / j)
		}
		triples += 3 * (pairs - r*r)
	}
	return (total - triples%mod + mod) % mod
}

func main() { fmt.Println(solve(1000000000000)) }
