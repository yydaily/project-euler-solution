package main

import (
	"fmt"
	"math/bits"
)

const mod int64 = 1000000007

func half(x int64) int64 { return (x + x%2*mod) / 2 }

func solve(m, w int) int64 {
	r, size := w-3, 1
	for size <= r {
		size *= 2
	}
	var ties, both int64
	for mask := 0; mask < size; mask++ {
		poly := make([]int64, 2*r+1)
		for d := 0; d <= r; d++ {
			for g := 0; g <= r-d; g++ {
				count := int64((w - 1 - g - d) / 2)
				if bits.OnesCount(uint(mask&g))%2 != 0 {
					count = -count
				}
				poly[r+d] += count
			}
			poly[r-d] = poly[r+d]
		}
		dp := []int64{1}
		left := dp
		for t := 0; t < (m+1)/2; t++ {
			if t == m/2 {
				left = dp
			}
			next := make([]int64, len(dp)+2*r)
			for j, c := range poly {
				if c == 0 {
					continue
				}
				for i, x := range dp {
					next[i+j] += x * c
				}
			}
			for i, x := range next {
				next[i] = (x%mod + mod) % mod
			}
			dp = next
		}
		// Align the two symmetric powers at their centers.
		if m%2 == 0 {
			left = dp
		}
		var center int64
		for i, x := range left {
			center = (center + x*dp[i+(m%2)*r]) % mod
		}
		if mask == 0 {
			ties = center
		}
		both = (both + center) % mod
	}
	for n := size; n > 1; n /= 2 {
		both = half(both)
	}
	count, total := int64(w*(w-1)*(w-2)/6), int64(1)
	for i := 0; i < m; i++ {
		total = total * count % mod
	}
	return (half((total+ties)%mod) + mod - both) % mod
}

func main() {
	fmt.Println(solve(8, 64))
}
