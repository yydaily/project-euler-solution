package main

import (
	"fmt"
	"math"
)

func solve(wanted int) int {
	const mod = 16 * 9 * 7
	var square [mod]bool
	var buckets [mod][]int
	for i := range square {
		square[i*i%mod] = true
	}
	b, start, bound, total := 2, 1, 10, 0
	for digits := 1; ; digits++ {
		for ; b*b*b < bound; b++ {
			cube := b * b * b
			for r, ok := range square {
				if ok {
					idx := (cube + r) % mod
					buckets[idx] = append(buckets[idx], cube)
				}
			}
		}
		if digits > 1 && digits%2 == 1 {
			start *= 10
		}
		for half := start; half < 10*start; half++ {
			x, tail := half, half
			if digits%2 == 1 {
				tail /= 10
			}
			for ; tail > 0; tail /= 10 {
				x = x*10 + tail%10
			}
			ways := 0
			for _, cube := range buckets[x%mod] {
				diff := x - cube
				if diff < 4 {
					break
				}
				r := int(math.Sqrt(float64(diff)))
				if r*r == diff {
					ways++
					if ways > 4 {
						break
					}
				}
			}
			if ways == 4 {
				total += x
				wanted--
				if wanted == 0 {
					return total
				}
			}
		}
		bound *= 10
	}
}
func main() { fmt.Println(solve(5)) }
