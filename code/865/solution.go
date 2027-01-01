package main

import (
	"fmt"
)

func solve(n int) int64 {
	const mod = 998244353
	var inner, all, den, total int64 = 1, 1, 1, 0
	for k := int64(1); k <= int64(n/3); k++ {
		// Keep a_k, b_k and the partial sum of b_k over a common denominator.
		scale := 2 * k * (2*k + 1) % mod
		correction := 180 * (13*k - 2) * (2*k + 1) % mod
		all = (1000*scale%mod*all - correction*inner%mod + mod) % mod
		inner = 27 * (3*k - 2) * (3*k - 1) % mod * inner % mod
		total = (scale*total + all) % mod
		den = scale * den % mod
	}
	answer, base := 9*total%mod, 10*den%mod
	for e := mod - 2; e > 0; e /= 2 {
		if e%2 == 1 {
			answer = answer * base % mod
		}
		base = base * base % mod
	}
	return answer
}

func main() {
	fmt.Println(solve(10000))
}
