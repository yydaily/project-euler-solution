package main

import "fmt"

func power(a, n, mod int64) int64 {
	result := int64(1)
	for n > 0 {
		if n%2 == 1 {
			result = result * a % mod
		}
		a = a * a % mod
		n /= 2
	}
	return result
}

func phi(n int64) int64 {
	result := n
	for _, p := range []int64{2, 3, 13} {
		if n%p == 0 {
			result -= result / p
		}
	}
	return result
}

func cycles(depth int, mod int64) int64 {
	if depth == 0 {
		return 10000 % mod
	}
	period := phi(mod)
	inner := phi(2 * period)
	// Lift reduced exponents past the non-coprime prime-power thresholds.
	h := (cycles(depth-1, inner)+inner-2)%inner + inner
	// Keep an extra factor of two for division in the second exponent.
	e := power(3, h, 2*period) + 4*period
	return power(2, e, mod) * power(3, (e-3)/2, mod) % mod
}

func main() { fmt.Println(cycles(3, 815730721)) } // 13^8
