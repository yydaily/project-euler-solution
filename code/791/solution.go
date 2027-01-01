package main

import (
	"fmt"
	"math"
)

func squares(k int64) int64 { return k * (k + 1) * (2*k + 1) / 6 }

func solve(n int64) int64 {
	var ans int64
	if n >= 3 {
		ans = 6
	}
	for u := int64(0); u*(u+1) <= n; u++ {
		low := u
		if low < 2 {
			low = 2
		}
		limit := 2*n - u*(u+1)
		high := int64((math.Sqrt(float64(4*limit+1)) - 1) / 2)
		below := squares(low - 1)
		for v := int64(0); v <= u; v++ {
			room := limit - v*(v+1)
			for high*(high+1) > room {
				high--
			}
			if high < low {
				break
			}
			count := high - low + 1
			part := squares(high) - below + count*(u*u+v*v)
			// The partner -v-1 has the same upper bound and a larger square.
			if v < u {
				part += part + count*(2*v+1)
			}
			ans += 2 * part
		}
		ans %= 433494437
	}
	return ans
}

func main() {
	fmt.Println(solve(100000000))
}
