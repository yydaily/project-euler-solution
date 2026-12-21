package main

import (
	"fmt"
)

const mod = 987898789

func journeys(n, k int) int {
	limit := n + k
	fact, inv := make([]int, limit+1), make([]int, limit+1)
	fact[0] = 1
	for i := 1; i <= limit; i++ {
		fact[i] = fact[i-1] * i % mod
	}
	x, v := fact[limit], 1
	for e := mod - 2; e > 0; e /= 2 {
		if e%2 == 1 {
			v = v * x % mod
		}
		x = x * x % mod
	}
	inv[limit] = v
	for i := limit; i > 0; i-- {
		inv[i-1] = inv[i] * i % mod
	}
	total := 0
	for end := 0; end <= n; end++ {
		left, arrivals, ways := 0, 1, 1
		for i := 0; i < n; i++ {
			back := k + i - arrivals
			right := back
			if i < end {
				right++
			}
			a, b := left, right
			if i > end {
				a--
			}
			if i < end {
				b--
			}
			if a < 0 || b < 0 {
				ways = 0
				break
			}
			ways = ways * fact[a+b] % mod * inv[a] % mod * inv[b] % mod
			left, arrivals = back, right
		}
		total += ways
	}
	return total % mod
}
func solve() int {
	total := 0
	for k := 1; k <= 10000; k *= 10 {
		total += journeys(500, k)
	}
	return total % mod
}

func main() {
	fmt.Println(solve())
}
