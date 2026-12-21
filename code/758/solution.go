package main

import (
	"fmt"
)

const mod int64 = 1000000007

func power2(e int64) int64 {
	var x, y int64 = 2, 1
	for ; e > 0; e /= 2 {
		if e%2 == 1 {
			y = y * x % mod
		}
		x = x * x % mod
	}
	return y
}

func quotient(u, v int64) int64 {
	var base, block, total int64 = power2(v), 1, 0
	for q := u / v; q > 0; q /= 2 {
		if q%2 == 1 {
			total = (total*base + block) % mod
		}
		block = block * (1 + base) % mod
		base = base * base % mod
	}
	return power2(u%v) * total % mod
}

// Capacities 2^u - 1 and 2^v - 1, u > v, gcd(u, v) = 1.
func pours(u, v int64) int64 {
	var a, b int64 = 1, 1
	for v > 1 {
		a, b = b, (a+quotient(u, v)*b)%mod
		u, v = v, u%v
	}
	return (2*b + mod - 2) % mod
}

func solve(limit int64) int64 {
	composite := make([]bool, limit)
	var powers []int64
	var total int64
	for p := int64(2); p < limit; p++ {
		if composite[p] {
			continue
		}
		for j := p * p; j < limit; j += p {
			composite[j] = true
		}
		u := p * p * p * p * p
		for _, v := range powers {
			total += pours(u, v)
		}
		powers = append(powers, u)
	}
	return total % mod
}
func main() { fmt.Println(solve(1000)) }
