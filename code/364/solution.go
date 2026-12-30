package main

import "fmt"

const mod int64 = 100000007

func power(x int64, e int) int64 {
	r := int64(1)
	for ; e > 0; e /= 2 {
		if e%2 == 1 {
			r = r * x % mod
		}
		x = x * x % mod
	}
	return r
}

func solve(n int) int64 {
	// a first-phase seats, r second-phase seats, k = a+1-r.
	a := int64((n + 2) / 3)
	r, k := int64(n)+1-2*a, 3*a-int64(n)
	fact := int64(1)
	for i := int64(2); i < a; i++ {
		fact = fact * i % mod
	}
	weight := fact * fact % mod * fact % mod * a % mod * power(2, int(r)) % mod
	denominator := int64(4) // Initially 4*k!, with k <= 2.
	if k == 2 {
		denominator *= 2
	}
	var numerator int64
	for {
		layouts := (4*a*k + r*(r-1)) % mod
		numerator = (numerator + weight*layouts) % mod
		if r < 2 {
			break
		}
		// Rescale the entire partial sum to the next common denominator.
		growth := 4 * (k + 1) * (k + 2) % mod * (k + 3) % mod
		denominator = denominator * growth % mod
		numerator = numerator * growth % mod
		weight = weight * a % mod * a % mod * (a + 1) % mod
		a, r, k = a+1, r-2, k+3
	}
	return numerator * power(denominator, int(mod-2)) % mod
}

func main() { fmt.Println(solve(1000000)) }
