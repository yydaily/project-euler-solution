package main

import (
	"fmt"
	"math"
)

func solve(n int64) int64 {
	const mod = 1000000000
	root := int64(math.Sqrt(float64(n)))
	for root*root > n {
		root--
	}
	for (root+1)*(root+1) <= n {
		root++
	}
	size := root + n/(root+1)
	values, sums := make([]int64, size+1), make([]int64, size+1)
	for i := int64(1); i <= size; i++ {
		v := size - i + 1
		if i <= size-root {
			v = n / i
		}
		values[i] = v
		x := v % (2 * mod)
		sums[i] = (x*(x+1)/2 - 1 + mod) % mod
	}
	var primes []int64
	for p := int64(2); p <= root; p++ {
		before := sums[size+2-p]
		if sums[size+1-p] == before {
			continue
		}
		primes = append(primes, p)
		for i := int64(1); values[i] >= p*p; i++ {
			q := values[i] / p
			j := size + 1 - q
			if q > root {
				j = i * p
			}
			sums[i] = (sums[i] - p*(sums[j]-before)%mod + mod) % mod
		}
	}
	// Reinsert composites by decreasing smallest prime.
	for t := len(primes) - 1; t >= 0; t-- {
		p := primes[t]
		before := sums[size+2-p]
		last := size + 1 - p*p
		if p*p > root {
			last = n / (p * p)
		}
		for i := last; i > 0; i-- {
			q := values[i] / p
			j := size + 1 - q
			if q > root {
				j = i * p
			}
			sums[i] = (sums[i] + sums[j] - before + mod) % mod
		}
	}
	return sums[1]
}
func main() { fmt.Println(solve(201820182018)) }
