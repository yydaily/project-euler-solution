package main

import (
	"fmt"
	"math/bits"
)

func oddCount(n int64) int64 {
	var counts [16]int64
	counts[1] = 1
	for n > 0 {
		var next [16]int64
		for mask := 1; mask < 16; mask++ {
			value := mask
			if n&1 != 0 {
				for j := 1; j <= 4; j++ {
					value ^= mask << j
				}
			}
			for parity := 0; parity < 2; parity++ {
				part := 0
				for j := 0; j < 4; j++ {
					part |= ((value >> (2*j + parity)) & 1) << j
				}
				if part != 0 {
					next[part] += counts[mask]
				}
			}
		}
		counts = next
		n >>= 1
	}
	var total int64
	for mask, ways := range counts {
		total += int64(bits.OnesCount(uint(mask))) * ways
	}
	return total
}
func main() {
	var total, n int64 = 0, 1
	for k := 1; k <= 18; k++ {
		n *= 10
		total += oddCount(n)
	}
	fmt.Println(total)
}
