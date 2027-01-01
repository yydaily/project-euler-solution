package main

import (
	"fmt"
)

func solve(n int) int64 {
	const mod = 999676999
	spf := make([]int, n+1)
	for p := 2; p*p <= n; p++ {
		if spf[p] != 0 {
			continue
		}
		for j := p * p; j <= n; j += p {
			if spf[j] == 0 {
				spf[j] = p
			}
		}
	}
	d, prefix := make([]int64, n+1), make([]int64, n)
	for i := range prefix {
		prefix[i] = 1
	}
	var total int64
	for k := 1; k <= n; k++ {
		p := spf[k]
		d[k] = 1
		if p != 0 {
			d[k] = int64(k/p) + int64(p)*d[k/p]
		}
		// Remove one largest part k. Only prefix sums through n-k are needed.
		for j := k; j <= n-k; j++ {
			prefix[j] = (prefix[j] + d[k]*prefix[j-k]) % mod
		}
		total += d[k] * prefix[n-k] % mod
	}
	return total % mod
}

func main() {
	fmt.Println(solve(50000))
}
