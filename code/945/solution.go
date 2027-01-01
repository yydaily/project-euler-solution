package main

import (
	"fmt"
	"math/bits"
)

func solve(n int) int64 {
	if n < 2 {
		return int64(n + 1)
	}
	top := bits.Len(uint(n)) - 1
	bad := make([]bool, 1<<(top-1))
	for d := 1; 2*d < top; d++ {
		for u := (1 << d) + 1; u < 1<<(d+1); u += 2 {
			square := 0
			for j := 0; j <= d; j++ {
				square |= ((u >> j) & 1) << (2 * j)
			}
			v := square
			bad[v>>1] = true
			for i := 1; i < 1<<(top-2*d-1); i++ {
				v ^= square << (bits.TrailingZeros(uint(i)) + 1)
				bad[v>>1] = true
			}
		}
	}
	total := int64(n + 1)
	for u := 1; u <= n/2; u += 2 {
		if bad[u>>1] {
			continue
		}
		degree := bits.Len(uint(u)) - 1
		end := 1 << ((top-degree)/2 + 1)
		v, left, right := 0, 0, 0
		for i := 1; i < end; i++ {
			v ^= u << (2 * bits.TrailingZeros(uint(i)))
			if v <= n {
				left++
			}
			if v <= n/2 {
				right++
			}
		}
		total += int64(left * right)
	}
	return total
}

func main() {
	fmt.Println(solve(10000000))
}
