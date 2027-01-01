package main

import (
	"fmt"
	"math"
)

const mod int64 = 1234567891

func solve(n int64) int64 {
	var table [3][65536]int64
	step := int64(2)
	for i := range table {
		v := int64(1)
		for j := range table[i] {
			table[i][j] = v
			v = v * step % mod
		}
		step = v
	}
	pow2 := func(e int64) int64 {
		v := table[0][e&65535] * table[1][(e>>16)&65535] % mod
		return v * table[2][e>>32] % mod
	}
	root := int64(math.Sqrt(float64(n)))
	for (root+1)*(root+1) <= n {
		root++
	}
	for root*root > n {
		root--
	}

	// Consecutive exponents for the small indices.
	first := pow2(n - root)
	bit, ans := first, int64(0)
	for i := root; i >= 2; i-- {
		x := n / i % mod
		triangle := x * (x + 1) / 2 % mod
		ans = (ans + bit*triangle) % mod
		bit = (bit + bit) % mod
	}

	// Combine the two contributions at each shared block boundary.
	top := n / (root + 1)
	ans = (ans + first*(top*(top+1)/2%mod)) % mod
	for q := int64(1); q <= top; q++ {
		ans = (ans - q*pow2(n-n/q)) % mod
	}
	return (ans + mod) % mod
}

func main() {
	fmt.Println(solve(100000000000000))
}
