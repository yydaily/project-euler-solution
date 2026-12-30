package main

import (
	"fmt"
)

func solve(n int) int64 {
	const mod int64 = 1001001011
	size := 1 << n
	next := func(x int) int {
		y := x >> (n - 3)
		bit := (y >> 2) & ((y >> 1) ^ y)
		return ((x << 1) & (size - 1)) | bit
	}
	degree := make([]byte, size)
	off, on := make([]int32, size), make([]int32, size)
	for x := range degree {
		top := x >> (n - 2)
		if top == 1 || top == 2 {
			degree[x] = 1
		} else if x&1 == 0 {
			degree[x] = 2
		}
		off[x], on[x] = 1, 1
	}
	for start := range degree {
		for x := start; degree[x] == 0; {
			degree[x] = 3 // processed, not a possible indegree
			y := next(x)
			off[y] = int32(int64(off[y]) * int64(off[x]+on[x]) % mod)
			on[y] = int32(int64(on[y]) * int64(off[x]) % mod)
			degree[y]--
			x = y
		}
	}
	result := int64(1)
	for start := range degree {
		if degree[start] != 1 {
			continue
		}
		var a, b, c, d int64 = 1, 0, 0, 1
		for x := start; degree[x] == 1; x = next(x) {
			degree[x] = 0
			a, b = (a+b)*int64(off[x])%mod, a*int64(on[x])%mod
			c, d = (c+d)*int64(off[x])%mod, c*int64(on[x])%mod
		}
		result = result * (a + d) % mod
	}
	return result
}
func main() { fmt.Println(solve(20)) }
