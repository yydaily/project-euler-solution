package main

import (
	"fmt"
	"sort"
)

func digits(n uint64) uint64 {
	const block uint64 = 1 << 17
	const mask = (1 << 48) - 1
	var twos, blocks uint64
	var queries []uint64
	for n > 0 {
		blocks += n / block
		queries = append(queries, n)
		n /= 2
		twos += n
	}
	sort.Slice(queries, func(i, j int) bool { return queries[i]%block < queries[j]%block })
	var product, linear, quadratic, odd uint64 = 1, 0, 0, 1
	result := uint64(1) << (twos % 4)
	for _, x := range queries {
		r, q := x%block, x/block
		for odd <= r {
			// Low three coefficients of the product of (odd + q*block).
			quadratic = (quadratic*odd + linear*block) & mask
			linear = (linear*odd + product*block) & mask
			product = product * odd & mask
			odd += 2
		}
		result = result * (product + q*(linear+q*quadratic)) & mask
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
