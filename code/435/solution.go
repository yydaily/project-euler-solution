package main

import (
	"fmt"
	"math/bits"
)

const mod uint64 = 1307674368000

func mul(a, b, m uint64) uint64 {
	hi, lo := bits.Mul64(a, b)
	_, r := bits.Div64(hi, lo, m)
	return r
}

func fib(n, m uint64) (uint64, uint64) {
	if n == 0 {
		return 0, 1
	}
	a, b := fib(n/2, m)
	c := mul(a, 2*b+m-a, m)
	d := (mul(a, a, m) + mul(b, b, m)) % m
	if n%2 != 0 {
		return d, (c + d) % m
	}
	return c, d
}

func polynomial(n, x uint64) uint64 {
	divisor := x*x + x - 1
	m := mod * divisor
	a, b := fib(n, m)
	power := uint64(1)
	for e, base := n+1, x; e > 0; e >>= 1 {
		if e&1 != 0 {
			power = mul(power, base, m)
		}
		base = mul(base, base, m)
	}
	numerator := (mul(power, a*x+b, m) + m - x) % m
	return numerator / divisor
}

func main() {
	var sum uint64
	for x := uint64(1); x <= 100; x++ {
		sum += polynomial(1000000000000000, x)
	}
	fmt.Println(sum % mod)
}
