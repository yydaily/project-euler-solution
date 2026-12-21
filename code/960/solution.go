package main

import (
	"fmt"
)

const mod = 1000000007

func power(base, exponent int) int {
	value := 1
	for i := 0; i < exponent; i++ {
		value = value * base % mod
	}
	return value
}
func solve(n int) int {
	choose := make([]int, n+1)
	choose[0] = 1
	for i := 1; i <= n; i++ {
		for j := i; j >= 1; j-- {
			choose[j] = (choose[j] + choose[j-1]) % mod
		}
	}
	sum := 0
	for k := 1; k <= n/2; k++ {
		edges := choose[k] * power(k, k-1) % mod
		edges = edges * power(n-k, n-k-1) % mod
		if 2*k == n {
			edges = edges * 500000004 % mod
		}
		sum = (sum + k*edges) % mod
	}
	for i := 2; i < n; i++ {
		sum = sum * i % mod
	}
	return sum
}

func main() {
	fmt.Println(solve(100))
}
