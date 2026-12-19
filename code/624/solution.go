package main

import (
	"fmt"
)

func power(a, e, p int64) int64 {
	result := int64(1)
	for ; e > 0; e /= 2 {
		if e%2 == 1 {
			result = result * a % p
		}
		a = a * a % p
	}
	return result
}
func solve(n, p int64) int64 {
	a, b, bit := int64(0), int64(1), int64(1)
	for bit <= n/2 {
		bit *= 2
	}
	for ; bit > 0; bit /= 2 {
		c := a * (2*b - a + p) % p
		d := (a*a + b*b) % p
		if n&bit == 0 {
			a, b = c, d
		} else {
			a, b = d, (c+d)%p
		}
	}
	// (a,b) = (F_n,F_{n+1})
	t, sign := power(2, n, p), int64(1)
	if n%2 != 0 {
		sign = -1
	}
	num := ((b-a+p)*t - sign + p) % p
	den := (t*t%p - (2*b-a+p)*t%p + sign + p) % p
	q := num * power(den, p-2, p) % p
	if q == 0 {
		return p
	}
	return q
}
func main() { fmt.Println(solve(1e18, 1000000009)) }
