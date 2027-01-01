package main

import (
	"fmt"
)

const mod int64 = 1000000007

func solve(n int64) int64 {
	if n == 1 {
		return 1
	}
	inv, phi := make([]int32, n+1), make([]int32, n/2+1)
	inv[1] = 1
	for i := range phi {
		phi[i] = int32(i)
	}
	var fact, factSum, swaps int64 = 1, 0, 0
	for i := int64(2); i <= n; i++ {
		inv[i] = int32(mod - mod/i*int64(inv[mod%i])%mod)
		if i <= n/2 && int64(phi[i]) == i {
			for j := i; j <= n/2; j += i {
				phi[j] -= phi[j] / int32(i)
			}
		}
		if i%2 == 0 {
			swaps += int64(inv[i])
		}
		fact = fact * i % mod
		if i < n {
			factSum += fact
		}
	}
	swaps %= mod
	var harmonic, pairs, both, i int64
	for d := n / 2; d >= 1; d-- {
		limit := n / d
		for i < limit {
			i++
			pairs = (pairs + 2*harmonic*int64(inv[i])) % mod
			harmonic = (harmonic + int64(inv[i])) % mod
		}
		term := int64(phi[d]) * int64(inv[d]) % mod * int64(inv[d]) % mod
		both = (both + term*pairs) % mod
	}
	both = (both + n - harmonic + mod) % mod
	scale := int64(inv[n]) * int64(inv[n-1]) % mod * ((mod + 1) / 2) % mod
	a := (n*(n-1) - both + swaps + mod) % mod * scale % mod
	b := ((n-n*harmonic+both-swaps)%mod + mod) % mod
	if n > 2 {
		b = b * scale % mod * int64(inv[n-2]) % mod
	} else {
		b = 0
	}
	coeff := (((n-2)*fact-factSum)%mod + mod) % mod
	rank := (1 + (fact-1)*a + coeff*b) % mod
	return fact * fact % mod * rank % mod
}

func main() {
	fmt.Println(solve(1000000))
}
