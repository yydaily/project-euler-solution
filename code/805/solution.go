package main

import (
	"fmt"
)

const mod int64 = 1000000007

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func power(a, e, m int64) int64 {
	r := int64(1)
	for ; e > 0; e /= 2 {
		if e%2 == 1 {
			r = r * a % m
		}
		a = a * a % m
	}
	return r
}

func order(m int64) int64 {
	rest, period := m, m
	for p := int64(2); rest > 1; p++ {
		if p*p > rest {
			p = rest
		}
		if rest%p != 0 {
			continue
		}
		period -= period / p
		for rest%p == 0 {
			rest /= p
		}
	}
	rest = period
	for p := int64(2); rest > 1; p++ {
		if p*p > rest {
			p = rest
		}
		if rest%p != 0 {
			continue
		}
		for rest%p == 0 {
			rest /= p
		}
		for period%p == 0 && power(10, period/p, m) == 1 {
			period /= p
		}
	}
	return period
}

func smallest(a, b int64) int64 {
	den := 10*b - a
	if den <= 0 {
		return 0
	}
	minLen := int64(1)
	for scale := int64(1); a*scale < b; scale *= 10 {
		minLen++
	}
	best, digit := mod, int64(0)
	for d := int64(1); d <= 9; d++ {
		if den%d != 0 {
			continue
		}
		m := den / d
		if gcd(m, 10) != 1 {
			continue
		}
		step := order(m)
		length := (minLen + step - 1) / step * step
		if length >= best {
			continue
		}
		scale := int64(1)
		for j := int64(1); j < length && j <= 8; j++ {
			scale *= 10
		}
		if ((d+1)*a-10*b)*scale >= d*b {
			continue
		}
		best, digit = length, d
	}
	if digit == 0 {
		return 0
	}
	return digit * b * (power(10, best, mod) - 1) % mod * power(den, mod-2, mod) % mod
}

func solve(limit int64) int64 {
	var total int64
	for u := int64(1); u <= limit; u++ {
		for v := int64(1); v <= limit; v++ {
			if gcd(u, v) == 1 {
				total += smallest(u*u*u, v*v*v)
			}
		}
	}
	return total % mod
}

func main() {
	fmt.Println(solve(200))
}
