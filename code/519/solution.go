package main

import (
	"fmt"
)

const mod int64 = 1000000000

func solve(n int) int64 {
	a, b, parts := make([]int64, n+1), make([]int64, n+1), make([]int64, n+1)
	a[0], b[0], parts[0] = 1, 1, 1
	// Build the two series from restricted partition counts.
	for k := 1; k*k <= n; k++ {
		sign := int64(1)
		if k%2 == 1 {
			sign = -1
		}
		for i := k; i <= n-k*k; i++ {
			parts[i] = (parts[i] + parts[i-k]) % mod
		}
		for i := k * k; i <= n; i++ {
			term := sign * parts[i-k*k]
			a[i] += term
			if i+k <= n {
				b[i+k] += term
			}
		}
	}
	num, den := make([]int64, n+1), make([]int64, n+1)
	for i := 1; i <= n; i++ {
		num[i] = (2*b[i] - 2*a[i] - b[i-1]) % mod
		den[i] = (b[i] - 2*num[i]) % mod
	}
	for i := 1; i <= n; i++ {
		value := 3 * num[i]
		for j := 1; j < i; j++ {
			value -= den[j] * num[i-j]
			if j%8 == 0 {
				value %= mod
			}
		}
		num[i] = value % mod
	}
	return (num[n] + mod) % mod
}
func main() { fmt.Printf("%09d\n", solve(20000)) }
