package main

import (
	"fmt"
)

const mod int64 = 1000000007

func solve(n int) int64 {
	a, half, middle := make([]int64, n+1), make([]int64, n+1), make([]int64, n+1)
	divisor, forest, inv := make([]int64, n+1), make([]int64, n+1), make([]int64, n+1)
	forest[0], inv[1] = 1, 1
	var prefix int64
	for i := 1; i <= n; i++ {
		if i > 1 {
			inv[i] = mod - mod/int64(i)*inv[mod%int64(i)]%mod
		}
		// Q*A=x, Q*H=x+x*H-x*Q/(1-x), Q*middle=x*H(x^2).
		var ai, mi int64
		if i == 1 {
			ai = 1
		}
		hi := ai + half[i-1] - 1
		if i%2 == 1 {
			mi = half[i/2]
		}
		for k := 1; k*(3*k-1)/2 < i; k++ {
			first := k * (3*k - 1) / 2
			sign := int64(1)
			if k%2 == 0 {
				sign = -1
			}
			for d := first; d <= first+k && d < i; d += k {
				ai += sign * a[i-d]
				hi += sign * (1 + half[i-d])
				mi += sign * middle[i-d]
			}
		}
		a[i] = (ai%mod + mod) % mod
		half[i] = (hi%mod + mod) % mod
		middle[i] = (mi%mod + mod) % mod
		end := a[i] - 1
		oriented := (half[i] - end - prefix + 2*mod) % mod
		prefix = (prefix + half[i]) % mod
		fixed := middle[i]
		if i%2 == 0 {
			fixed += half[i/2]
		}
		small := int64(1 + max(0, (i-2)/2))
		center := end - int64(max(0, i-2))
		trees := (small + center + (oriented+fixed)*500000004 + mod) % mod
		for j := i; j <= n; j += i {
			divisor[j] = (divisor[j] + int64(i)*trees) % mod
		}
		for j := 1; j <= i; j++ {
			forest[i] = (forest[i] + divisor[j]*forest[i-j]) % mod
		}
		forest[i] = forest[i] * inv[i] % mod
	}
	return forest[n]
}
func main() { fmt.Println(solve(2019)) }
