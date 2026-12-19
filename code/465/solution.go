package main

import (
	"fmt"
	"math"
)

const mod int64 = 1000000007

func power(a, e int64) int64 {
	a %= mod
	if a == 0 {
		return 0
	} // Actual exponent is positive.
	result := int64(1)
	for ; e > 0; e >>= 1 {
		if e&1 != 0 {
			result = result * a % mod
		}
		a = a * a % mod
	}
	return result
}

func solve(n int64) int64 {
	bound := min(n, 5000000)
	phi := make([]int64, bound+1)
	for i := range phi {
		phi[i] = int64(i)
	}
	for p := int64(2); p <= bound; p++ {
		if phi[p] == p {
			for j := p; j <= bound; j += p {
				phi[j] -= phi[j] / p
			}
		}
	}
	small := make([]int64, bound+1)
	for i := int64(1); i <= bound; i++ {
		small[i] = small[i-1] + phi[i]
	}

	// Totient prefix sums at floor(n/i), modulo mod and mod-1.
	limit := n / (bound + 1)
	count, exponent := make([]int64, limit+1), make([]int64, limit+1)
	for i := limit; i >= 1; i-- {
		x := n / i
		s, cut := int64(math.Sqrt(float64(x))), x/(bound+1)
		var common, a, b int64
		for d := int64(1); d <= s; d++ {
			q := x / d
			common += phi[d] * (q - s)
			if d == 1 {
				continue
			}
			if d <= cut {
				a += count[i*d]
				b += exponent[i*d]
			} else {
				common += small[q]
			}
		}
		u, v := x, x+1
		if x%2 == 0 {
			u /= 2
		} else {
			v /= 2
		}
		m := mod - 1
		count[i] = ((u%mod)*(v%mod) - common - a) % mod
		exponent[i] = ((u%m)*(v%m) - common - b) % m
	}

	product := int64(1)
	var singles, opposite, prev, prevExp int64
	for left := int64(1); left <= n; {
		r := n / left
		right := n / r
		var now, exp int64
		if right <= bound {
			now, exp = small[right], small[right]
		} else {
			now, exp = count[r], exponent[r]
		}
		pairs := (4*(now-prev)%mod + mod) % mod
		e := (4*(exp-prevExp)%(mod-1) + mod - 1) % (mod - 1)
		product = product * power(r+1, e) % mod
		term := pairs * (r % mod) % mod
		singles = (singles + term) % mod
		opposite = (opposite + term*(r%mod)) % mod
		prev, prevExp = now, exp
		left = right + 1
	}
	return ((product*product-1-2*singles*product+opposite)%mod + mod) % mod
}

func main() { fmt.Println(solve(96889010407)) }
