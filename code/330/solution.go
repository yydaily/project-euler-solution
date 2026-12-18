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
	result := int64(1)
	for i := int64(1); i <= n && i <= p; i++ {
		result = result * i % p
	}
	for k := int64(0); k < p; k++ {
		// All falling factorials after i = n mod p vanish.
		falling, value := int64(1), int64(0)
		for i := int64(0); i <= n%p; i++ {
			value += falling * power(k, n-i, p)
			falling = falling * (n - i) % p
		}
		result -= power(2, p-1-k, p) * value
	}
	return (result%p + p) % p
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
