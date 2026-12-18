package main

import (
	"fmt"
	"math"
)

const mod = 100000000

func solve(n int64) int64 {
	// Adjacent quotient products and the ordinary divisor summatory function.
	var total int64
	for k := int64(1); k <= n; {
		q := n / k
		end := n / q
		count := (end-k)*q + n/(end+1) + end - k + 1
		total = (total + (q%mod)*(count%mod)) % mod
		k = end + 1
	}

	// Count ordered triples with product <= n by inclusion-exclusion.
	c := int64(1)
	for (c+1)*(c+1)*(c+1) <= n {
		c++
	}
	triples := c * c * c
	for i := int64(1); i <= c; i++ {
		x := n / i
		r := int64(math.Sqrt(float64(x)))
		var pairs int64
		for j := int64(1); j <= c; j++ {
			pairs += x / j
		}
		for j := c + 1; j <= r; j++ {
			pairs += 2 * (x / j)
		}
		triples += 3 * (pairs - r*r)
	}
	return (total - triples%mod + mod) % mod
}

func main() { fmt.Println(solve(1000000000000)) }
