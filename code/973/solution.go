package main

import (
	"fmt"
)

const mod = 1000000007

func solve(n int) int {
	all, sum := 1, 0
	for i := 1; i < n; i++ {
		all = 2 * all % mod
	}
	f := make([]int, n+1)
	for b := 1; b <= n; b *= 2 {
		f[0] = 1
		for i := 1; i <= n; i++ {
			value := 2 * f[i-1]
			if i >= b {
				value -= 3 * f[i-b]
			}
			if i > b {
				value += 2 * f[i-b-1]
			}
			if i == 1 {
				value--
			}
			if i == b {
				value++
			}
			if i == b+1 {
				value--
			}
			f[i] = (value + 4*mod) % mod
		}
		odd := (all - f[n] + mod) * 500000004 % mod
		sum = (sum + b*odd) % mod
	}
	return (sum + mod - n%2) % mod
}

func main() {
	fmt.Println(solve(10000))
}
