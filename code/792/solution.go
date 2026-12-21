package main

import (
	"fmt"
	"math/bits"
)

func valuation(n uint64) uint64 {
	m, numerator, sum := n+1, uint64(1), uint64(0)
	for j := 0; j < 64; j++ {
		k := m + uint64(j)
		if j > 0 {
			sum *= k >> bits.TrailingZeros64(k)
			numerator *= 1 - 2*k
		}
		shift := j + bits.OnesCount64(k)
		sum += numerator << shift
	}
	if sum == 0 {
		panic("Increase precision")
	}
	return m + uint64(bits.TrailingZeros64(sum))
}

func solve(limit uint64) uint64 {
	var total uint64
	for i := uint64(1); i <= limit; i++ {
		total += valuation(i * i * i)
	}
	return total
}

func main() {
	fmt.Println(solve(10000))
}
