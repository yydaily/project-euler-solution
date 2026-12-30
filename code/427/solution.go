package main

import "fmt"

const mod = 1000000009

func power(base, exponent int64) int64 {
	result := int64(1)
	for exponent > 0 {
		if exponent&1 != 0 {
			result = result * base % mod
		}
		base = base * base % mod
		exponent >>= 1
	}
	return result
}

func main() {
	const n = 7500000
	fact, left := make([]int32, n+1), make([]int32, n+1)
	fact[0] = 1
	for i := int64(1); i <= n; i++ {
		fact[i] = int32(int64(fact[i-1]) * i % mod)
	}

	invFact := power(int64(fact[n]), mod-2)
	invN := power(n, mod-2)
	left[n] = int32(power(n, n) * invFact % mod)
	for m := int64(n); m > 0; m-- {
		left[m-1] = int32(int64(left[m]) * m % mod * invN % mod)
	}

	// For fixed j, every block length k uses the same (1-n)^(j-1)/j!.
	right := power(mod+1-n, n-1) * invFact % mod
	invBase := power(mod+1-n, mod-2)
	var total int64
	for j := int64(n); j >= 1; j-- {
		for m := n - j; m >= 0; m -= j {
			weight := ((n-1)*m + n*j) % mod
			term := int64(fact[m+j-1]) * int64(left[m]) % mod
			total += term * right % mod * weight % mod
		}
		right = right * j % mod * invBase % mod
	}
	fmt.Println(total % mod)
}
