package main

import (
	"fmt"
)

const mod int64 = 1000000007

func solve(n int64) int64 {
	inv, pairs, phi := make([]int64, n+1), make([]int64, n+1), make([]int64, n+1)
	inv[1] = 1
	for i := range phi {
		phi[i] = int64(i)
	}
	var harmonic, swaps int64
	for i := int64(1); i <= n; i++ {
		if i > 1 {
			inv[i] = mod - mod/i*inv[mod%i]%mod
		}
		if i > 1 && phi[i] == i {
			for j := i; j <= n; j += i {
				phi[j] -= phi[j] / i
			}
		}
		pairs[i] = (pairs[i-1] + 2*harmonic*inv[i]) % mod
		harmonic = (harmonic + inv[i]) % mod
		if i%2 == 0 {
			swaps += inv[i]
		}
	}
	swaps %= mod
	both := (n - harmonic + mod) % mod
	for d := int64(1); d <= n; d++ {
		term := phi[d] * inv[d] % mod * inv[d] % mod
		both = (both + term*pairs[n/d]) % mod
	}
	scale := inv[n] * inv[n-1] % mod * ((mod + 1) / 2) % mod
	a := (n*(n-1) - both + swaps + mod) % mod * scale % mod
	b := ((n-n*harmonic+both-swaps)%mod + mod) % mod
	b = b * scale % mod * inv[n-2] % mod
	var rank, fact int64 = 1, 1
	for r := int64(1); r < n; r++ {
		fact = fact * r % mod
		rank = (rank + fact*r%mod*((a+(r-1)*b)%mod)) % mod
	}
	fact = fact * n % mod
	return fact * fact % mod * rank % mod
}

func main() {
	fmt.Println(solve(1000000))
}
