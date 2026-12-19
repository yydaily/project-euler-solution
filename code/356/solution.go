package main

import "fmt"

const mod = 100000000

// Reduce each product using x^3 = a*x^2 - n.
func multiply(u, v [3]int64, a, n int64) [3]int64 {
	var w [5]int64
	for i, x := range u {
		for j, y := range v {
			w[i+j] += x * y
		}
	}
	for i := 4; i >= 3; i-- {
		t := w[i] % mod
		w[i-1] += a * t
		w[i-3] -= n * t
	}
	for i := 0; i < 3; i++ {
		w[i] = (w[i]%mod + mod) % mod
	}
	return [3]int64{w[0], w[1], w[2]}
}
func trace(n, exponent int64) int64 {
	a := (int64(1) << n) % mod
	result, base := [3]int64{1, 0, 0}, [3]int64{0, 1, 0}
	for ; exponent > 0; exponent /= 2 {
		if exponent%2 == 1 {
			result = multiply(result, base, a, n)
		}
		base = multiply(base, base, a, n)
	}
	return (3*result[0] + a*result[1] + (a*a%mod)*result[2]) % mod
}
func main() {
	var total int64
	for n := int64(1); n <= 30; n++ {
		total += trace(n, 987654321) - 1
	}
	fmt.Println((total + mod) % mod)
}
