package main

import (
	"fmt"
	"math"
)

func root(n int64) int64 {
	r := int64(math.Sqrt(float64(n)))
	if r*r > n {
		r--
	}
	if (r+1)*(r+1) <= n {
		r++
	}
	return r
}

func solve(limit int64) int64 {
	split, capSize := int64(16000), int64(12000000)
	if limit/3 < split {
		split = limit / 3
	}
	if limit/3 < capSize {
		capSize = limit / 3
	}
	freeCount := make([]int32, capSize+1)
	for i := 1; i < len(freeCount); i++ {
		freeCount[i] = 1
	}
	for d := 2; d*d < len(freeCount); d++ {
		for i := d * d; i < len(freeCount); i += d * d {
			freeCount[i] = 0
		}
	}
	for i := 1; i < len(freeCount); i++ {
		freeCount[i] += freeCount[i-1]
	}

	// For larger arguments count squarefree scales by Mobius inversion.
	m := root(limit / 3)
	mu := make([]int8, m+1)
	composite := make([]bool, m+1)
	for i := range mu {
		mu[i] = 1
	}
	for p := int64(2); p <= m; p++ {
		if composite[p] {
			continue
		}
		for i := p; i <= m; i += p {
			mu[i] = -mu[i]
			if i > p {
				composite[i] = true
			}
		}
		for i := p * p; i <= m; i += p * p {
			mu[i] = 0
		}
	}
	prefix := make([]int32, m+1)
	for i := 1; i < len(prefix); i++ {
		prefix[i] = prefix[i-1] + int32(mu[i])
	}
	squarefree := func(u int64) int64 {
		if u <= capSize {
			return int64(freeCount[u])
		}
		// Count pairs d^2*j <= u directly for small d and by j for the rest.
		cut := int64(math.Cbrt(float64(u)))
		var count int64
		for d := int64(1); d <= cut; d++ {
			if mu[d] != 0 {
				count += int64(mu[d]) * (u / (d * d))
			}
		}
		last := u / ((cut + 1) * (cut + 1))
		for j := int64(1); j <= last; j++ {
			count += int64(prefix[root(u/j)] - prefix[cut])
		}
		return count
	}

	// Sides are s*x^2, s*x*(x+h), s*(x+h)^2. Strict triangle inequality.
	low := make([]int64, root(limit/13)+1)
	for h := int64(0); h < int64(len(low)); h++ {
		low[h] = (h+root(5*h*h))/2 + 1
	}

	var total int64
	for s := int64(1); s <= split; s++ {
		if freeCount[s] == freeCount[s-1] {
			continue
		}
		bound := limit / s
		for h := int64(0); 13*h*h <= bound; h++ {
			high := (root(12*bound-3*h*h) - 3*h) / 6
			if high >= low[h] {
				total += high - low[h] + 1
			}
		}
	}

	// Above the split, enumerate pairs and count all eligible scales at once.
	bound := limit / (split + 1)
	for h := int64(0); 13*h*h <= bound; h++ {
		high := (root(12*bound-3*h*h) - 3*h) / 6
		for x := low[h]; x <= high; x++ {
			q := 3*x*(x+h) + h*h
			total += squarefree(limit/q) - int64(freeCount[split])
		}
	}
	return total
}

func main() { fmt.Println(solve(25_000_000_000_000)) }
