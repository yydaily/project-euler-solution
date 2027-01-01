package main

import (
	"fmt"
)

const mod int64 = 1111211113

func solve(n int) int64 {
	bound := 2 * n
	var primes []int
	prime := make([]int, bound+1)
	for p := 2; p <= bound; p++ {
		if prime[p] == 0 {
			primes = append(primes, p)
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
		inv[i] = inv[i] * inv[i-1] % mod
	}
	for i := 1; i <= n; i++ {
		weight[i] = mu[n/i]
	}
	return (visit(n, 1, 1, 0, primes, weight, inv) + mod) % mod
}

func visit(n, s, r, start int, primes []int, weight, inv []int64) int64 {
	ways, subtotal := int64(1), weight[r]
	for i := 1; i <= min(s, n)-r; i++ {
		ways = ways * int64(s-r-i+1) % mod
		subtotal += ways * inv[i] % mod * weight[r+i]
	}
	total := subtotal % mod
	limit := n / r
	for j := start; j < len(primes); j++ {
		p := primes[j]
		prev, count, power := 1, (p+1)/2, p
		if p == 2 {
			count = 2
		}
		if count > limit {
			break
		}
		for count <= limit {
			total += visit(n, s*power, r*count, j+1, primes, weight, inv)
			next := prev + power*(p-1)/2
			if p == 2 {
				next = 2 * count
			}
			prev, count = count, next
			power *= p
		}
	}
	return total % mod
}

func main() {
	fmt.Println(solve(10000))
}
