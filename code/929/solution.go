package main

import (
	"fmt"
)

func solve(n int) int64 {
	const mod int64 = 1111124111
	const half = mod / 2
	coeff := make([]int64, n+1)
	f := make([]int64, n+1)
	var prev, term int64 = 0, 1
	for k := 1; k <= n; k++ {
		for j := k; j <= n; j += k {
			coeff[j] += term
		}
		prev, term = term, (prev-term+mod)%mod
	}
	for i := 1; i <= n; i++ {
		coeff[i] = (coeff[i]+half)%mod - half
	}
	f[0] = 1
	for i := 1; i <= n; i++ {
		var acc int64
		for start := 0; start < i; start += 24 {
			end := start + 24
			if end > i {
				end = i
			}
			for j := start; j < end; j++ {
				acc += f[j] * coeff[i-j]
			}
			acc %= mod
		}
		if acc > half {
			acc -= mod
		}
		if acc < -half {
			acc += mod
		}
		f[i] = acc
	}
	return (f[n] + mod) % mod
}

func main() {
	fmt.Println(solve(100000))
}
