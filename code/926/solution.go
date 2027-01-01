package main

import (
	"fmt"
	"math"
)

const mod int64 = 1000000007

func power(x int64, e int) int64 {
	result := int64(1)
	for e > 0 {
		if e%2 == 1 {
			result = result * x % mod
		}
		x = x * x % mod
		e /= 2
	}
	return result
}

func solve(n int) int64 {
	if n < 2 {
		return 0
	}
	r := int(math.Sqrt(float64(n)))
	small, large := make([]int, r+1), make([]int, r+1)
	var exps, counts []int
	for i := 1; i <= r; i++ {
		small[i] = i - 1
		large[i] = n/i - 1
	}
	for p := 2; p <= r; p++ {
		if small[p] == small[p-1] {
			continue
		}
		prev := small[p-1]
		for i := 1; i <= r && i <= n/(p*p); i++ {
			q := i * p
			if q <= r {
				large[i] -= large[q] - prev
			} else {
				large[i] -= small[n/q] - prev
			}
		}
		for i := r; i >= p*p; i-- {
			small[i] -= small[i/p] - prev
		}
		e := 0
		for x := n / p; x > 0; x /= p {
			e += x
		}
		if len(exps) == 0 || exps[len(exps)-1] != e {
			exps = append(exps, e)
			counts = append(counts, 0)
		}
		counts[len(counts)-1]++
	}
	// For p > r, the exponent in n! is exactly floor(n/p).
	last := small[r]
	for e := r; e >= 1; e-- {
		if large[e] == last {
			continue
		}
		exps = append(exps, e)
		counts = append(counts, large[e]-last)
		last = large[e]
	}
	var total int64
	for start := 1; start <= exps[0]; {
		end := exps[0]
		ways := int64(1)
		for i, e := range exps {
			if e < start {
				break
			}
			q := e / start
			if e/q < end {
				end = e / q
			}
			ways = ways * power(int64(q+1), counts[i]) % mod
		}
		total = (total + int64(end-start+1)*(ways-1)) % mod
		start = end + 1
	}
	return (total + mod) % mod
}

func main() {
	fmt.Println(solve(10000000))
}
