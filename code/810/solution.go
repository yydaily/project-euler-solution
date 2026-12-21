package main

import (
	"fmt"
	"math/bits"
)

func solve(target int) int {
	if target == 1 {
		return 2
	}
	target--
	const degree = 26
	marked := make([]uint64, 1<<(degree-6))
	for i := 1; i < 1<<degree; i++ {
		if marked[i>>6]>>(i&63)&1 != 0 {
			continue
		}
		p := 2*i + 1
		target--
		if target == 0 {
			return p
		}
		d := bits.Len(uint(p)) - 1
		if 2*d > degree {
			continue
		}
		// Odd cofactors follow Gray code. Store the product without bit 0.
		product := i
		for j := 1; j < 1<<(degree-d); j++ {
			product ^= p * (j & -j)
			marked[product>>6] |= 1 << (product & 63)
		}
	}
	panic("Increase degree")
}

func main() {
	fmt.Println(solve(5000000))
}
