package main

import (
	"fmt"
)

func solve(n int) int64 {
	const mod int64 = 1001001011
	size := 1 << n
	edge, degree := make([]int, size), make([]int, size)
	off, on := make([]int64, size), make([]int64, size)
	for x := range edge {
		y := x >> (n - 3)
		bit := (y >> 2) & ((y >> 1) ^ y)
		edge[x] = ((x << 1) & (size - 1)) | bit
		degree[edge[x]]++
		off[x], on[x] = 1, 1
	}
	queue := make([]int, 0, size)
	for x, d := range degree {
		if d == 0 {
			queue = append(queue, x)
		}
	}
	for i := 0; i < len(queue); i++ {
		x := queue[i]
		y := edge[x]
		off[y] = off[y] * (off[x] + on[x]) % mod
		on[y] = on[y] * off[x] % mod
		degree[y]--
		if degree[y] == 0 {
			queue = append(queue, y)
		}
	}
	result := int64(1)
	for start := range edge {
		if degree[start] == 0 {
			continue
		}
		var a, b, c, d int64 = 1, 0, 0, 1
		for x := start; degree[x] != 0; x = edge[x] {
			degree[x] = 0
			a, b = (a+b)*off[x]%mod, a*on[x]%mod
			c, d = (c+d)*off[x]%mod, c*on[x]%mod
		}
		result = result * (a + d) % mod
	}
	return result
}
func main() { fmt.Println(solve(20)) }
