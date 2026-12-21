package main

import (
	"fmt"
	"math/big"
)

func solve() int64 {
	const mod = 1000000007
	n := new(big.Int).Exp(big.NewInt(7), big.NewInt(777), nil)
	size := n.BitLen()
	poly, choose, next := make([]int64, size+1), make([]int64, size+1), make([]int64, size+1)
	poly[0], choose[0] = 1, 1
	for s := 1; s <= size; s++ {
		for j := s; j > 0; j-- {
			choose[j] = (choose[j] + choose[j-1]) % mod
		}
		for j := 0; j < s; j++ {
			k := 2*j + int(n.Bit(s-1))
			lo, hi := k-s, k+1
			if lo < 0 {
				lo = 0
			}
			if hi > s {
				hi = s
			}
			var sum int64
			for i := lo; i < hi; i++ {
				sum += poly[i] * choose[k-i]
				if i&7 == 7 {
					sum %= mod
				}
			}
			next[j] = sum % mod
		}
		poly, next = next, poly
	}
	return poly[0]
}

func main() {
	fmt.Println(solve())
}
