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

func geometric(base, q int64) int64 {
	var block, total int64 = 1, 0
	for ; q > 0; q /= 2 {
		if q%2 == 1 {
			total = (total*base + block) % mod
		}
		block = block * (1 + base) % mod
		base = base * base % mod
	}
	return total
}

func quotient(u, v int64) int64 {
	return power2(u%v) * geometric(power2(v), u/v) % mod
}

// Return 2^u, 2^v and the coefficients of the final count.
func lift(u, v int64) (int64, int64, int64, int64) {
	if v == 1 {
		return power2(u), 2, 0, 1
	}
	x, y, a, b := lift(v, u%v)
	q := y * geometric(x, u/v) % mod
	return (q*(x-1) + y) % mod, x, b, (a + q*b) % mod
}

func pours(u, v int64) int64 {
	_, _, a, b := lift(u, v)
	return (2*(a+b) + mod - 2) % mod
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
