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
			v = (v - derivative[j]*h[i-j]) % mod
		}
		derivative[i] = (v + mod) % mod
		connected[i] = derivative[i] * inv[i] % mod
	}
	connected[1]--
	power := connected
	bit := 1
	for 2*bit <= k {
		bit *= 2
	}
	for bit > 1 {
		bit /= 2
		power = multiply(power, power)
		if k&bit != 0 {
			power = multiply(power, connected)
		}
	}
	var total int64
	for i, x := range power {
		total = (total + x*exp[n-i]) % mod
	}
	return total * factorial % mod * exp[k] % mod
}
func main() { fmt.Println(solve(10000, 10)) }
