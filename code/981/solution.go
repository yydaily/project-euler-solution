package main

import (
	"fmt"
)

const mod = 888888883

func solve(limit int) int {
	n := 3 * limit * limit * limit
	fact, inv := make([]int, n+1), make([]int, n+1)
	fact[0] = 1
	for i := 1; i <= n; i++ {
		fact[i] = fact[i-1] * i % mod
	}
	x, v := fact[n], 1
	for e := mod - 2; e > 0; e /= 2 {
		if e%2 == 1 {
			v = v * x % mod
		}
		x = x * x % mod
	}
	inv[n] = v
	for i := n; i > 0; i-- {
		inv[i-1] = inv[i] * i % mod
	}
	multinomial := func(a, b, c int) int { return fact[a+b+c] * inv[a] % mod * inv[b] % mod * inv[c] % mod }
	sum := 0
	for i := 0; i < limit; i++ {
		for j := i % 2; j < limit; j += 2 {
			for k := i % 2; k < limit; k += 2 {
				a, b, c := i*i*i, j*j*j, k*k*k
				sum += multinomial(a, b, c)
				// All even cubes are divisible by eight.
				if i%2 == 0 {
					sum += multinomial(a/2, b/2, c/2)
				}
			}
		}
	}
	return sum % mod * ((mod + 1) / 2) % mod
}

func main() {
	fmt.Println(solve(88))
}
