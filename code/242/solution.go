package main

import (
	"fmt"
	"math/bits"
)

// Sum 2^popcount(i) for 0 <= i < size.
func prefix(size int64) int64 {
	if size == 0 {
		return 0
	}
	half := size / 2
	total := 3 * prefix(half)
	if size%2 != 0 {
		total += 1 << bits.OnesCount64(uint64(half))
	}
	return total
}

func main() { fmt.Println(prefix((1_000_000_000_000 + 3) / 4)) }
