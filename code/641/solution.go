package main

import (
	"fmt"
	"math"
)

func root(x int64) int64 {
	r := int64(math.Sqrt(float64(x)))
	for r*r > x {
		r--
	}
	for (r+1)*(r+1) <= x {
		r++
	}
	return r
}
func solve(bound int64) int64 {
	const limit = 1000000
	mu, prefix := make([]int8, limit+1), make([]int32, limit+1)
	positive, hi := int64(0), int64(limit)
	for i := range mu {
		mu[i] = 1
	}
	composite := make([]bool, limit+1)
	for p := 2; p <= limit; p++ {
		if composite[p] {
			continue
		}
		for j := p; j <= limit; j += p {
			composite[j] = true
			mu[j] = -mu[j]
		}
		if p <= limit/p {
			for j := p * p; j <= limit; j += p * p {
				mu[j] = 0
			}
		}
	}
	for i := 1; i <= limit; i++ {
		prefix[i] = prefix[i-1] + int32(mu[i])
		if mu[i] == 1 {
			positive++
		}
	}
	memo := make(map[int64]int64)
	var mertens func(int64) int64
	mertens = func(x int64) int64 {
		if x <= limit {
			return int64(prefix[x])
		}
		if v, ok := memo[x]; ok {
			return v
		}
		result := int64(1)
		for left := int64(2); left <= x; {
			q := x / left
			right := x / q
			result -= (right - left + 1) * mertens(q)
			left = right + 1
		}
		memo[x] = result
		return result
	}
	var total int64
	for a := int64(1); a*a*a <= bound; a++ {
		x := root(bound / (a * a * a))
		if x <= limit {
			// The requested upper bounds decrease with a.
			for hi > x {
				if mu[hi] == 1 {
					positive--
				}
				hi--
			}
			total += positive
		} else {
			var free int64
			for d := int64(1); d*d <= x; d++ {
				free += int64(mu[d]) * (x / (d * d))
			}
			total += (free + mertens(x)) / 2
		}
	}
	return total
}
func main() { fmt.Println(solve(1e18)) }
