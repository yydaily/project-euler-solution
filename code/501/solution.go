package main

import (
	"fmt"
	"math"
)

func solve(n int64) int64 {
	root := int64(math.Sqrt(float64(n)))
	low, high := make([]int64, root+1), make([]int64, root+1)
	var primes []int64
	for i := int64(1); i <= root; i++ {
		low[i], high[i] = i-1, n/i-1
	}
	lookup := func(d int64) int64 {
		if d <= root {
			return high[d]
		}
		return low[n/d]
	}
	// Sieve all distinct floor quotients together, largest first.
	for p := int64(2); p <= root; p++ {
		if low[p] == low[p-1] {
			continue
		}
		count := int64(len(primes))
		end := min(root, n/(p*p))
		for i := int64(1); i <= end; i++ {
			high[i] -= lookup(i*p) - count
		}
		for j := root; j >= p*p; j-- {
			low[j] -= low[j/p] - count
		}
		primes = append(primes, p)
	}
	var total int64
	for i, p := range primes {
		cube := p * p * p
		if cube > n {
			break
		}
		if cube <= n/p/cube {
			total++
		}
		total += lookup(cube)
		if p <= n/cube {
			total--
		}
		for j := i + 1; j < len(primes); j++ {
			q := primes[j]
			if q > n/(p*q) {
				break
			}
			total += lookup(p*q) - int64(j+1)
		}
	}
	return total
}
func main() { fmt.Println(solve(1000000000000)) }
