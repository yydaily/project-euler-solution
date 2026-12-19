package main

import (
	"fmt"
	"math/bits"
)

func solve(digits int) int64 {
	const mod int64 = 1000267129
	var allowed [1024]int64
	for mask := 1; mask < 1024; mask++ {
		size := int64(bits.OnesCount(uint(mask)))
		first := size - int64(mask&1)
		for j := 0; j < digits; j++ {
			allowed[mask] = (allowed[mask]*size + first) % mod
		}
	}
	exact := allowed
	for bit := 1; bit < 1024; bit <<= 1 {
		for mask := range exact {
			if mask&bit != 0 {
				exact[mask] = (exact[mask] + mod - exact[mask^bit]) % mod
			}
		}
	}
	total, disjoint := allowed[1023], int64(0)
	for mask, v := range exact {
		disjoint = (disjoint + v*allowed[1023^mask]) % mod
	}
	ordered := (total*(total-1) + mod - disjoint) % mod
	return ordered * ((mod + 1) / 2) % mod
}
func main() { fmt.Println(solve(18)) }
