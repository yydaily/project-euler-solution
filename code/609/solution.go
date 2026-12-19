package main

import (
	"fmt"
)

func solve(n int) int64 {
	composite := make([]bool, n+1)
	composite[0], composite[1] = true, true
	for p := 2; p*p <= n; p++ {
		if !composite[p] {
			for i := p * p; i <= n; i += p {
				composite[i] = true
			}
		}
	}
	size := 0
	for p := 2; p <= n; p++ {
		if !composite[p] {
			size++
		}
	}
	primes, pi := make([]int32, size+1), make([]int32, size+1)
	index := 0
	for p := 2; p <= n; p++ {
		if !composite[p] {
			primes[index] = int32(p)
			index++
		}
	}
	primes[size] = int32(n + 1)
	for i := 1; i <= size; i++ {
		pi[i] = pi[i-1]
		if !composite[i] {
			pi[i]++
		}
	}
	var counts [32]int64
	for i := 0; i < size; i++ {
		gap := int64(primes[i+1] - primes[i] - 1)
		k := 0
		for x := int32(i + 1); x > 0; x = pi[x] {
			if composite[x] {
				k++
			}
			counts[k]++
			counts[k+1] += gap
		}
	}
	const mod = 1000000007
	product := int64(1)
	for _, c := range counts {
		if c > 0 {
			product = product * (c % mod) % mod
		}
	}
	return product
}
func main() { fmt.Println(solve(100000000)) }
