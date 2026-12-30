package main

import (
	"fmt"
	"math"
)

func root(n int64) int64 {
	r := int64(math.Sqrt(float64(n)))
	if r*r > n {
		return r - 1
	}
	if (r+1)*(r+1) <= n {
		return r + 1
	}
	return r
}
func count(bound int64, special bool, mu []int8) int64 {
	var total int64
	first := int64(1)
	if special {
		first = 9
	}
	end := root(50 * bound / (133 * first * first))
	next, prefix := first, int64(0)
	for d := end; d > 0; d-- {
		if mu[d] == 0 || special && d%13 == 0 {
			continue
		}
		limit := bound / (d * d)
		last := root(50 * limit / 133)
		// Rows with 13*q*q <= 4*limit remain complete as d decreases.
		full := root(4 * limit / 13)
		for ; next <= full; next++ {
			if special && next%13 == 0 {
				continue
			}
			lo, hi := root(3*next*next), (5*next-1)/2
			if special {
				prefix += (hi+4*next)/13 - (lo+4*next)/13
			} else {
				prefix += hi - lo
			}
		}
		subtotal := prefix
		for q := next; q <= last; q++ {
			if special && q%13 == 0 {
				continue
			}
			lo := root(3 * q * q)
			gap := 1 + root(13*q*q-4*limit-1)
			hi := (5*q - gap) / 2
			if hi <= lo {
				continue
			}
			if special {
				subtotal += (hi+4*q)/13 - (lo+4*q)/13
			} else {
				subtotal += hi - lo
			}
		}
		total += int64(mu[d]) * subtotal
	}
	return total
}
func solve(n int64) int64 {
	if n < 3 {
		return 0
	}
	size := root(n / 2)
	mu := make([]int8, size+1)
	for i := range mu {
		mu[i] = 2
	}
	mu[1] = 1
	for p := int64(2); p <= size; p++ {
		if mu[p] != 2 {
			continue
		}
		for j := p; j <= size; j += p {
			if mu[j] == 2 {
				mu[j] = -1
			} else {
				mu[j] = -mu[j]
			}
		}
		for j := p * p; j <= size; j += p * p {
			mu[j] = 0
		}
	}
	return count(n, false, mu) - count(n, true, mu) + count(13*n, true, mu)
}
func main() { fmt.Println(solve(100000000000000)) }
