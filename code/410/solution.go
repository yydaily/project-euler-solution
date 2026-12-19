package main

import (
	"fmt"
	"math"
)

func count(r, x int) int64 {
	cache := make(map[int]int64)
	divisors := func(n int) int64 {
		if v, ok := cache[n]; ok {
			return v
		}
		root := int(math.Sqrt(float64(n)))
		total := -int64(root) * int64(root)
		for i := 1; i <= root; i++ {
			total += 2 * int64(n/i)
		}
		cache[n] = total
		return total
	}
	limit := int(math.Sqrt(float64(min(r, x))))
	mu := make([]int64, limit+1)
	composite := make([]bool, limit+1)
	for i := range mu {
		mu[i] = 1
	}
	for p := 2; p <= limit; p++ {
		if composite[p] {
			continue
		}
		for i := p; i <= limit; i += p {
			composite[i] = true
			mu[i] *= -1
		}
		for i := p * p; i <= limit; i += p * p {
			mu[i] = 0
		}
	}
	var total int64
	for s := 1; s <= limit; s++ {
		if mu[s] == 0 {
			continue
		}
		a, b := r/(s*s), x/(s*s)
		var previous, previousOdd int64
		for left := 1; left <= min(a, b); {
			u, v := a/left, b/left
			end := min(a/u, b/v)
			full := divisors(end)
			var odd int64
			if s%2 != 0 {
				odd = full - 2*divisors(end/2) + divisors(end/4)
			}
			pairs := int64(u) * int64(v)
			total += mu[s] * ((full-previous)*(pairs+pairs%2) + (odd-previousOdd)*(pairs-pairs%2))
			previous, previousOdd = full, odd
			left = end + 1
		}
	}
	return total
}

func main() { fmt.Println(2 * count(100_000_000, 1_000_000_000)) }
