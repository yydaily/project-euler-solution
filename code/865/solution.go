package main

import (
	"fmt"
)

func solve(n int) int64 {
	const mod = 998244353
	size := n / 3
	inner, square, all := make([]int64, size+1), make([]int64, size+1), make([]int64, size+1)
	inner[0], all[0] = 1, 1
	var answer int64
	for k := 1; k <= size; k++ {
		for j := 0; j < k; j++ {
			square[k-1] = (square[k-1] + inner[j]*inner[k-1-j]) % mod
		}
		var a, b int64
		for j := 0; j < k; j++ {
			a = (a + square[j]*inner[k-1-j]) % mod
			b = (b + square[j]*all[k-1-j]) % mod
		}
		inner[k] = 9 * a % mod
		all[k] = 10 * b % mod
		answer = (answer + 9*b) % mod // No leading zero.
	}
	return answer
}

func main() {
	fmt.Println(solve(10000))
}
