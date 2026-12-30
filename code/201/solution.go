package main

import (
	"fmt"
	"math/big"
	"math/bits"
)

func main() {
	// Bit s records whether sum s occurs at least once or at least twice.
	var seen, repeated [51]big.Int
	seen[0].SetInt64(1)
	var added, duplicates, overlap big.Int
	total := 0
	for i := 1; i <= 100; i++ {
		square := uint(i * i)
		total += i * i
		for k := min(i, 50); k >= max(1, i - 50); k-- {
			added.Lsh(&seen[k-1], square)
			duplicates.Lsh(&repeated[k-1], square)
			overlap.And(&seen[k], &added)
			duplicates.Or(&duplicates, &overlap)
			repeated[k].Or(&repeated[k], &duplicates)
			seen[k].Or(&seen[k], &added)
		}
	}
	// Complementary 50-element subsets pair unique sums to total.
	var unique big.Int
	unique.Xor(&seen[50], &repeated[50])
	count := 0
	for _, word := range unique.Bits() {
		count += bits.OnesCount(uint(word))
	}
	fmt.Println(int64(count) * int64(total) / 2)
}
