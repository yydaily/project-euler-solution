package main

import (
	"fmt"
)

const mod int64 = 1111211113

func solve(n int) int64 {
	bound := 160 * n
	prime := make([]int, bound+1)
	for p := 2; p <= bound; p++ {
		if prime[p] == 0 {
			for j := p; j <= bound; j += p {
				prime[j] = p
			}
		}
	}
	mu, inv, weight := make([]int64, n+1), make([]int64, n+1), make([]int64, n+1)
	mu[1], inv[1] = 1, 1
	for i := 2; i <= n; i++ {
		p := prime[i]
		if i/p%p != 0 {
			mu[i] = -mu[i/p]
		}
		inv[i] = mod - mod/int64(i)*inv[mod%int64(i)]%mod
	}
	for i := 2; i <= n; i++ {
		mu[i] += mu[i-1]
	}
	for i := 1; i <= n; i++ {
		weight[i] = mu[n/i]
	}
	var total int64
	for s := 1; s <= bound; s++ {
		x, required := s, 1
		for x > 1 {
			p, power := prime[x], 1
			for x%p == 0 {
				x /= p
				power *= p
			}
			if p == 2 {
				required *= power
			} else {
				count := 1
				for power > 1 {
					count += (power - power/p) / 2
					power = power / p / p
				}
				required *= count
			}
		}
		if required > n {
			continue
		}
		ways, subtotal := int64(1), weight[required]
		for i := 1; i+required <= s && i+required <= n; i++ {
			ways = ways * int64(s-required-i+1) % mod * inv[i] % mod
			subtotal += ways * weight[required+i]
		}
		total = (total + subtotal) % mod
	}
	return (total + mod) % mod
}

func main() {
	fmt.Println(solve(10000))
}
