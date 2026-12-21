package main

import (
	"fmt"
)

func solve(n int64) int64 {
	const mod = 1000000007
	var total int64
	for size := int64(1); n > 0; size *= 4 {
		k := n
		if k > size {
			k = size
		}
		for place := int64(1); place <= size; place *= 4 {
			count := k
			if place < size {
				period := 4 * place
				tail := k % period
				if tail > place {
					tail = place
				}
				count -= k/period*place + tail
			}
			total = (total + 6*(place%mod)*(count%mod)) % mod
		}
		n -= k
	}
	return total
}

func main() {
	fmt.Println(solve(1000000000000000000))
}
