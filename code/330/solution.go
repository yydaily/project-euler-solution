package main

import "fmt"

func power(a, n, p int64) int64 {
	v := int64(1)
	for n > 0 {
		if n%2 == 1 {
			v = v * a % p
		}
		a = a * a % p
		n /= 2
	}
	return v
}

func residue(n, p int64) int64 {
	factorial := int64(1)
	for i := int64(1); i <= n && i <= p; i++ {
		factorial = factorial * i % p
	}
	// Evaluate both polynomial sums by Horner's rule.
	r, result := n%p, int64(0)
	for k := int64(0); k < p; k++ {
		falling, value := int64(1), int64(1)
		for i := int64(0); i < r; i++ {
			falling = falling * (n - i) % p
			value = (value*k + falling) % p
		}
		result = (2*result + value*power(k, n-r, p)) % p
	}
	return (factorial - result + p) % p
}

func solve(n int64) int64 {
	result, modulus := int64(0), int64(1)
	for _, p := range []int64{7, 11, 73, 101, 137} {
		delta := (residue(n, p) - result%p + p) * power(modulus%p, p-2, p) % p
		result += delta * modulus
		modulus *= p
	}
	return result
}

func main() { fmt.Println(solve(1000000000)) }
