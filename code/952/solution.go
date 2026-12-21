package main

import (
	"fmt"
	"math/big"
)

func power(a, b, m int) int {
	return int(new(big.Int).Exp(big.NewInt(int64(a)), big.NewInt(int64(b)), big.NewInt(int64(m))).Int64())
}

func solve(a, n int) int {
	composite := make([]bool, n+1)
	for i := 2; i*i <= n; i++ {
		if !composite[i] {
			for j := i * i; j <= n; j += i {
				composite[j] = true
			}
		}
	}
	result := 1
	for p := 2; p <= (n+1)/2; p++ {
		if composite[p] {
			continue
		}
		e, v := 0, 1
		for u := n / p; u > 0; u /= p {
			e += u
		}
		if p == 2 {
			u := a - 1
			if a%4 == 3 {
				u = a + 1
			}
			for u /= 2; u%2 == 0; u /= 2 {
				v++
			}
		} else {
			for m := p * p; v < e && power(a, p-1, m) == 1; m *= p {
				v++
				if v == e {
					break
				}
			}
		}
		k := e - v
		if k < 0 {
			k = 0
		}
		if p == 2 && e >= 2 && a%4 == 3 && k == 0 {
			k = 1
		}
		// Only larger exponents from other primes can affect the lcm.
		step := p
		for i := 0; i < k && step <= n; i++ {
			step *= p
		}
		if p != 2 {
			step *= 2
		}
		for r := step + 1; r <= n; r += step {
			if composite[r] {
				continue
			}
			u, t := r-1, 0
			for u%p == 0 {
				u /= p
			}
			for x := power(a, u, r); x != 1; x = power(x, p, r) {
				t++
			}
			if t > k {
				k = t
			}
		}
		result = result * power(p, k, a) % a
	}
	return result
}

func main() {
	fmt.Println(solve(1000000007, 10000000))
}
