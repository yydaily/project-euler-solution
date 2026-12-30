package main

import (
	"fmt"
)

const mod int64 = 1020202009

func inverse(x int64) int64 {
	result := int64(1)
	for e := mod - 2; e > 0; e /= 2 {
		if e%2 != 0 {
			result = result * x % mod
		}
		x = x * x % mod
	}
	return result
}
func solve(n int) int64 {
	fact := int64(1)
	for i := 2; i <= n; i++ {
		fact = fact * int64(i) % mod
	}
	inv, coeff := make([]int64, n+1), make([]int64, n/2+1)
	inv[n] = inverse(fact)
	for i := n; i > 0; i-- {
		inv[i-1] = inv[i] * int64(i) % mod
	}
	// Solve cos(x) F(x) = 1 + sin(x) for the required parity.
	coeff[0] = 1
	for i := 1; i <= n/2; i++ {
		var value int64
		if n%2 != 0 {
			value = inv[2*i+1]
			if i%2 != 0 {
				value = -value
			}
		}
		// Eight pairs fit in a signed 64-bit accumulator.
		for j := 1; j < i; j += 2 {
			value += inv[2*j]*coeff[i-j] - inv[2*j+2]*coeff[i-j-1]
			if j%16 == 15 {
				value %= mod
			}
		}
		if i%2 != 0 {
			value += inv[2*i]
		}
		coeff[i] = (value%mod + mod) % mod
	}
	return fact * coeff[n/2] % mod
}
func main() { fmt.Println(solve(24680)) }
