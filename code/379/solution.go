package main

import (
	"fmt"
	"math"
)

func orderedTriples(x int64) int64 {
	var total int64
	for a := int64(1); a*a*a <= x; a++ {
		y := x / a
		m := int64(math.Sqrt(float64(y)))
		// Sort a <= b <= c. Correct multiplicities for a=b and b=c.
		var count int64
		for b := a; b <= m; b++ {
			count += y/b - b + 1
		}
		total += 6*count - 3*(y/a-a+1) - 3*(m-a+1) + 1
	}
	return total
}

func solve(n int64) int64 {
	root := int64(math.Sqrt(float64(n)))
	// Sentinel 2 means not visited. Only primes up to sqrt(root) are needed.
	mu := make([]int8, root+1)
	for i := range mu {
		mu[i] = 2
	}
	var primes []int64
	if root > 0 {
		mu[1] = 1
	}
	for i := int64(2); i <= root; i++ {
		if mu[i] == 2 {
			mu[i] = -1
			if i <= root/i {
				primes = append(primes, i)
			}
		}
		for _, p := range primes {
			if p > root/i {
				break
			}
			if i%p == 0 {
				mu[i*p] = 0
				break
			}
			mu[i*p] = -mu[i]
		}
	}
	var total int64
	for d := int64(1); d <= root; d++ {
		if mu[d] != 0 {
			total += int64(mu[d]) * orderedTriples(n/(d*d))
		}
	}
	return (total + n) / 2 // Each diagonal pair was counted just once.
}

func main() { fmt.Println(solve(1_000_000_000_000)) }
