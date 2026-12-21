package main

import (
	"fmt"
)

const mod = 1000000007

func power(a, b int) int {
	v := 1
	a %= mod
	for ; b > 0; b /= 2 {
		if b%2 == 1 {
			v = v * a % mod
		}
		a = a * a % mod
	}
	return v
}
func solve(n int) int {
	stirling, inv := [55]int{1}, [55]int{}
	for j := 1; j < 55; j++ {
		inv[j] = power(j, mod-2)
	}
	total, product, invFact := n%mod, 1, 1
	for k := 1; k < 54; k++ {
		prime := k > 1
		for j := 2; j*j <= k; j++ {
			if k%j == 0 {
				prime = false
			}
		}
		if prime {
			if product > (n-k)/k {
				break
			}
			product *= k
		}
		count := (n - k) / product
		if count == 0 {
			break
		}
		for j := k; j > 0; j-- {
			stirling[j] = (j*stirling[j] + stirling[j-1]) % mod
		}
		stirling[0] = 0
		invFact = invFact * inv[k] % mod
		falling, sum := (count+1)%mod, 0
		for j := 1; j <= k && j <= count; j++ {
			falling = falling * ((count + 1 - j) % mod) % mod
			sum = (sum + stirling[j]*falling%mod*inv[j+1]) % mod
		}
		term := power(product, k) * sum % mod * invFact % mod
		if k%2 == 1 {
			term = mod - term
		}
		total = (total + term) % mod
	}
	return total
}

func main() {
	fmt.Println(solve(1000000000000000000))
}
