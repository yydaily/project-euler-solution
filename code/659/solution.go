package main

import (
	"fmt"
)

func solve(n int64) int64 {
	const mod = 1000000000000000000
	remaining := make([]int64, n+1)
	largest := make([]int32, n+1)
	for i := int64(1); i <= n; i++ {
		remaining[i] = 4*i*i + 1
	}
	var total int64
	for i := int64(1); i <= n; i++ {
		p := remaining[i]
		total = (total + max(p, int64(largest[i]))) % mod
		// Neither residue recurs within the range when p > n+i.
		if p <= 1 || p > n+i {
			continue
		}
		for _, start := range []int64{p - i, p + i} {
			for j := start; j <= n; j += p {
				largest[j] = max(largest[j], int32(p))
				for remaining[j]%p == 0 {
					remaining[j] /= p
				}
			}
		}
	}
	return total
}
func main() { fmt.Printf("%018d\n", solve(10000000)) }
