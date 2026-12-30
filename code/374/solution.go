package main

import (
	"fmt"
	"math"
)

const mod int64 = 982451653

func solve(n int64) int64 {
	// k is the first block not completely covered, possibly starting at n+1.
	k := (int64(math.Sqrt(float64(8*n+17))) - 3) / 2
	start := k * (k + 3) / 2
	cut := k + 2 - (n - start)
	var fact, omitted, partial, twice int64 = 1, 0, 0, 2
	for j := int64(2); j <= k+2; j++ {
		// Both sums use (j-1)! when the newly added factor is omitted.
		omitted = (j*omitted + fact) % mod
		if j >= cut {
			partial = (j*partial + fact) % mod
		}
		updated := fact * j % mod
		if j < k+2 {
			// Twice the exceptional product is (j-1)! + j!.
			twice = (twice + (j-2)*(2*omitted+fact+updated)) % mod
		}
		fact = updated
	}
	return (twice*((mod+1)/2) + k*partial) % mod
}

func main() { fmt.Println(solve(100_000_000_000_000)) }
