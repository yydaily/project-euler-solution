package main

import (
	"fmt"
)

const mod int64 = 1234567891

func inverse(a int64) int64 {
	b, x, y := mod, int64(1), int64(0)
	for b != 0 {
		q := a / b
		a, b = b, a%b
		x, y = y, x-q*y
	}
	if a != 1 {
		panic("noninvertible scale")
	}
	return (x + mod) % mod
}

func solve(n int64) int64 {
	var term, den, sum int64 = 1, 1, 0
	for m := int64(1); 2*m <= n; m++ {
		u := m + 1
		scale := u * u % mod
		weight := scale
		if 2*m < n {
			weight = (u + 4*m) * u % mod
		}
		sum = (sum*scale + term*weight) % mod
		den = den * scale % mod
		term = 4 * term * (2*m + 1) % mod * (2*m + 1) % mod
	}
	return 2 * sum % mod * inverse(den) % mod
}

func main() {
	fmt.Println(solve(10000000))
}
