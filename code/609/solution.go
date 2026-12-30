package main

import (
	"fmt"
)

func isPrime(composite []uint64, x int) bool {
	return x == 2 || (x%2 == 1 && composite[x>>7]&(1<<((x>>1)&63)) == 0)
}

func solve(n int) int64 {
	// One bit per odd number. Bit zero stands for 1.
	composite := make([]uint64, (n>>7)+1)
	composite[0] = 1
	for p := 3; p*p <= n; p += 2 {
		if isPrime(composite, p) {
			for i := p * p; i <= n; i += 2 * p {
				composite[i>>7] |= 1 << ((i >> 1) & 63)
			}
		}
	}
	var counts [32]int64
	var chain, nonprime [32]int
	first, end := 2, 3
	for first <= n {
		for end <= n && !isPrime(composite, end) {
			end += 2
		}
		gap := int64(min(end, n+1) - first - 1)
		// pi(x) only changes when x advances to a prime.
		for j := 0; ; j++ {
			chain[j]++
			if !isPrime(composite, chain[j]) {
				nonprime[j] = 1
				break
			}
			nonprime[j] = 0
		}
		k := 0
		for j := 0; chain[j] != 0; j++ {
			k += nonprime[j]
			counts[k]++
			counts[k+1] += gap
		}
		first, end = end, end+2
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
