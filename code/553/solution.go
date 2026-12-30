package main

import (
	"fmt"
)

const mod int64 = 1000000007

func multiply(a, b []int64) []int64 {
	out := make([]int64, len(a))
	for i, x := range a {
		for j, y := range b[:len(a)-i] {
			out[i+j] = (out[i+j] + x*y) % mod
		}
	}
	return out
}
func solve(n, k int) int64 {
	inv, exp, h := make([]int64, n+1), make([]int64, n+1), make([]int64, n+1)
	derivative, connected := make([]int64, n+1), make([]int64, n+1)
	inv[1], exp[0], h[0] = 1, 1, 1
	families, factorial := int64(1), int64(1)
	for i := 1; i <= n; i++ {
		t := int64(i)
		if i > 1 {
			inv[i] = mod - mod/t*inv[mod%t]%mod
		}
		exp[i] = exp[i-1] * inv[i] % mod
		factorial = factorial * t % mod
		families = 2 * families * families % mod
		h[i] = families * exp[i] % mod
		// Extract the logarithmic derivative.
		v := t * h[i]
		for j := 1; j < i; j++ {
			v -= derivative[j] * h[i-j]
			if j%8 == 0 {
				v %= mod
			}
		}
		derivative[i] = (v%mod + mod) % mod
		connected[i] = derivative[i] * inv[i] % mod
	}
	connected[1]--
	power := make([]int64, n+1)
	switch k {
	case 1:
		power = connected
	case 2:
		power = multiply(connected, connected)
	default:
		// F = A/z, G = F^k. Compare coefficients in F*G' = k*F'*G.
		power[k] = 1
		for i := 1; i <= n-k; i++ {
			var sum, weighted int64
			for j := 1; j <= i; j++ {
				term := connected[j+1] * power[k+i-j] % mod
				sum += term
				weighted += int64(j) * term
			}
			v := (int64(k+1)*(weighted%mod) - int64(i)*(sum%mod)) % mod
			power[k+i] = (v + mod) * inv[i] % mod
		}
	}
	var total int64
	for i, x := range power {
		total = (total + x*exp[n-i]) % mod
	}
	return total * factorial % mod * exp[k] % mod
}
func main() { fmt.Println(solve(10000, 10)) }
