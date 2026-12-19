package main

import (
	"fmt"
)

const mod int64 = 1000000007

func count(k int, n int64) int64 {
	poly := []int64{1}
	for degree := 0; n > 0; degree++ {
		digit := int(n % int64(k))
		n /= int64(k)
		// Sliding sums multiply by the geometric polynomial.
		for pass := 0; pass < degree+2; pass++ {
			out := make([]int64, len(poly)+k-1)
			var window int64
			for i := range out {
				if i < len(poly) {
					window += poly[i]
				}
				if i >= k {
					window -= poly[i-k]
				}
				out[i] = window % mod
			}
			poly = out
		}
		next := make([]int64, 0, len(poly)/k+1)
		for i := digit; i < len(poly); i += k {
			next = append(next, poly[i])
		}
		poly = next
	}
	return poly[0]
}
func solve() int64 {
	var total int64
	for k := 2; k <= 10; k++ {
		total += count(k, 100000000000000)
	}
	return total % mod
}
func main() { fmt.Println(solve()) }
