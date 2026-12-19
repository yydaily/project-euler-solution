package main

import (
	"fmt"
)

const mod int64 = 1000000007

func solve(n int) int64 {
	a, half, end := make([]int64, n+1), make([]int64, n+1), make([]int64, n+1)
	divisor, forest, inv := make([]int64, n+1), make([]int64, n+1), make([]int64, n+1)
	a[1], forest[0], inv[1] = 1, 1, 1
	for d := 1; d < n; d++ {
		for i := d + 1; i <= n; i++ {
			a[i] = (a[i] + a[i-d]) % mod
		}
	}
	for i := 1; i <= n; i++ {
		if i > 1 {
			inv[i] = mod - mod/int64(i)*inv[mod%int64(i)]%mod
		}
		end[i] = (a[i] + mod - 1) % mod
		half[i] = end[i]
		var oriented, fixed int64
		if i%2 == 0 {
			fixed = half[i/2]
		}
		for j := 1; j < i; j++ {
			half[i] = (half[i] + a[j]*half[i-j]) % mod
			oriented = (oriented + end[j]*half[i-j]) % mod
			if 2*j < i {
				fixed = (fixed + half[j]*a[i-2*j]) % mod
			}
		}
		small := int64(1 + max(0, (i-2)/2))
		center := end[i] - int64(max(0, i-2))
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
