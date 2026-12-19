package main

import (
	"fmt"
	"sort"
)

func digits(n uint64) uint64 {
	const block uint64 = 1 << 24
	const mask = block*block - 1
	var twos, blocks uint64
	var queries []uint64
	for n > 0 {
		blocks += n / block
		queries = append(queries, n)
		n /= 2
		twos += n
	}
	sort.Slice(queries, func(i, j int) bool { return queries[i]%block < queries[j]%block })
	var product, derivative, odd uint64 = 1, 0, 1
	result := uint64(1) << (twos % 4)
	for _, x := range queries {
		r, q := x%block, x/block
		for odd <= r {
			derivative = (derivative*odd + product) % block
			product = product * odd & mask
			odd += 2
		}
		result = result * (product + (q*derivative%block)*block) & mask
	}
	for ; odd < block; odd += 2 {
		product = product * odd & mask
	}
	for blocks > 0 {
		if blocks&1 != 0 {
			result = result * product & mask
		}
		product = product * product & mask
		blocks >>= 1
	}
	return result
}
func main() {
	n := uint64(1)
	for i := uint64(2); i <= 20; i++ {
		n *= i
	}
	fmt.Printf("%012X\n", digits(n))
}
