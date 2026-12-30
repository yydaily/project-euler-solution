package main

import (
	"fmt"
	"math/big"
	"math/bits"
	"slices"
)

func solve(limit int) int64 {
	var sides []int64
	var powers [24]int64
	powers[0] = 1
	for i := 1; i < len(powers); i++ {
		powers[i] = powers[i-1] * 3
	}
	var best big.Int
	var total, perimeter int64
	// Equal low-bit states give the same side for any common high bits.
	prefixes := []int{0}
	for bit := 1; bit <= limit; bit *= 2 {
		counts := make(map[[5]int]int)
		var kept []int
		for _, high := range [2]int{0, bit} {
			for _, low := range prefixes {
				n := low + high
				if n > limit {
					break
				}
				key := [5]int{bits.OnesCount(uint(n)), bits.OnesCount(uint(3 * n)), bits.OnesCount(uint(n + 1)), 3 * n / (2 * bit), (n + 1) / (2 * bit)}
				counts[key]++
				if counts[key] <= 4 {
					kept = append(kept, n)
				}
			}
		}
		prefixes = kept
	}

	previous := 1
	for _, n := range prefixes[1:] {
		total += int64(n-previous) * perimeter
		previous = n
		x := int64(1)<<bits.OnesCount(uint(3*n)) + powers[bits.OnesCount(uint(n))] + int64(bits.OnesCount(uint(n+1)))
		i, _ := slices.BinarySearch(sides, x)
		if i+3 >= len(sides) || sides[i+3] != x {
			sides = slices.Insert(sides, i, x)
			for j := max(0, i-3); j <= i && j+3 < len(sides); j++ {
				block := sides[j : j+4]
				p := block[0] + block[1] + block[2] + block[3]
				if p <= 2*block[3] {
					continue
				}
				score := big.NewInt(1)
				for _, y := range block {
					score.Mul(score, big.NewInt(p-2*y))
				}
				cmp := score.Cmp(&best)
				if cmp > 0 || cmp == 0 && p > perimeter {
					best.Set(score)
					perimeter = p
				}
			}
		}
	}
	return total + int64(limit-previous+1)*perimeter
}
func main() { fmt.Println(solve(3000000)) }
