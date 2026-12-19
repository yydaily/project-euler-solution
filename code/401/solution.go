package main

import (
	"fmt"
	"math"
)

const mod = 1_000_000_000

func squares(n int64) int64 {
	a, b, c := n, n+1, 2*n+1
	if a%2 == 0 {
		a /= 2
	} else {
		b /= 2
	}
	if a%3 == 0 {
		a /= 3
	} else if b%3 == 0 {
		b /= 3
	} else {
		c /= 3
	}
	return (a % mod) * (b % mod) % mod * (c % mod) % mod
}

func solve(n int64) int64 {
	m := int64(math.Sqrt(float64(n)))
	overlap := squares(m)
	var sum int64
	for i := int64(1); i <= m; i++ {
		q := n / i
		sum += (i*i%mod)*(q%mod)%mod + squares(q) - overlap
	}
	return (sum%mod + mod) % mod
}

func main() { fmt.Println(solve(1_000_000_000_000_000)) }
