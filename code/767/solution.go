package main

import (
	"fmt"
)

const mod int64 = 1000000007

func power(x, e, p int64) int64 {
	y := int64(1)
	for ; e > 0; e /= 2 {
		if e%2 == 1 {
			y = y * x % p
		}
		x = x * x % p
	}
	return y
}
func transform(a []int64, p int64, inverse bool) {
	n := len(a)
	for i, j := 1, 0; i < n; i++ {
		bit := n / 2
		for j&bit != 0 {
			j ^= bit
			bit /= 2
		}
		j ^= bit
		if i < j {
			a[i], a[j] = a[j], a[i]
		}
	}
	for h := 1; h < n; h *= 2 {
		e := (p - 1) / int64(2*h)
		if inverse {
			e = p - 1 - e
		}
		root := power(3, e, p)
		for i := 0; i < n; i += 2 * h {
			w := int64(1)
			for j := i; j < i+h; j++ {
				x, y := a[j], a[j+h]*w%p
				a[j], a[j+h] = (x+y)%p, (x-y+p)%p
				w = w * root % p
			}
		}
	}
}
func solve(k int, n int64) int64 {
	size := 1
	for size <= 2*k {
		size *= 2
	}
	fact, inv := make([]int64, k+1), make([]int64, k+1)
	fact[0] = 1
	for i := 1; i <= k; i++ {
		fact[i] = fact[i-1] * int64(i) % mod
	}
	inv[k] = power(fact[k], mod-2, mod)
	for i := k; i > 0; i-- {
		inv[i-1] = inv[i] * int64(i) % mod
	}
	value, lower := make([]int64, k+1), make([]int64, k+1)
	base := int64(1)
	primes := []int64{998244353, 1004535809, 469762049}
	for _, p := range primes {
		a := make([]int64, size)
		for i := 0; i <= k; i++ {
			a[i] = power(inv[i], 16, mod) % p
		}
		transform(a, p, false)
		norm := power(int64(size), p-2, p)
		for i := range a {
			a[i] = a[i] * a[i] % p * norm % p
		}
		transform(a, p, true)
		recip := power(base%p, p-2, p)
		for i := 0; i <= k; i++ {
			digit := (a[i] - lower[i]%p + p) % p * recip % p
			value[i] = (value[i] + digit*(base%mod)) % mod
			if p != primes[2] {
				lower[i] += digit * base
			}
		}
		if p != primes[2] {
			base *= p
		}
	}
	mu := (power(2, n/int64(k), mod) - 2 + mod) % mod
	var total int64
	for i := 0; i <= k; i++ {
		choose := fact[k] * inv[i] % mod * inv[k-i] % mod
		ways := value[i] * power(fact[i], 16, mod) % mod
		total = (total*mu + choose*ways) % mod
	}
	return total
}
func main() { fmt.Println(solve(100000, 10000000000000000)) }
