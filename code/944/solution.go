package main

import (
	"fmt"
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
	ans, before := int64(0), pow2(n-1)
	for left := int64(2); left <= n; {
		q := n / left
		right := n / q
		after := pow2(n - right)
		x := q % mod
		triangle := x * (x + 1) / 2 % mod
		ans = (ans + (before-after)*triangle) % mod
		before = after
		left = right + 1
	}
	return (ans + mod) % mod
}

func main() {
	fmt.Println(solve(100000000000000))
}
