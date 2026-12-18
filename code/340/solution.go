package main

import "fmt"

const mod = 1000000000

func power(base int64, exponent int) int64 {
	v := int64(1)
	for i := 0; i < exponent; i++ {
		v *= base
	}
	return v
}

func triangle(n int64) int64 {
	// Divide before reducing modulo the even modulus.
	if n%2 == 0 {
		return (n / 2 % mod) * ((n + 1) % mod) % mod
	}
	return (n % mod) * ((n + 1) / 2 % mod) % mod
}

func solve(a, b, c int64) int64 {
	q, r := b/a, b%a
	floors := ((a%mod)*triangle(q-1) + (q%mod)*((r+1)%mod)) % mod
	constant := 4 * (a - c) % mod
	step := (4*a - 3*c) % mod
	return (triangle(b) + constant*((b+1)%mod) + step*floors) % mod
}

func main() { fmt.Printf("%09d\n", solve(power(21, 7), power(7, 21), power(12, 7))) }
