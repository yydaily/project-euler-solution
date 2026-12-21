package main

import (
	"fmt"
)

const mod int64 = 1000000007

func solve(n int64) int64 {
	// m[i][j] sums x^i * popcount(x)^j for 0 <= x < prefix.
	var m [3][3]int64
	var prefix, ones int64
	mask := int64(1)
	for mask <= (n+1)/2 {
		mask *= 2
	}
	for ; mask > 0; mask /= 2 {
		var next [3][3]int64
		for i := 0; i < 3; i++ {
			var even, odd [3]int64
			for j := 0; j < 3; j++ {
				even[j] = (1 << i) * m[i][j]
				odd[j] = even[j]
				if i == 1 {
					odd[j] += m[0][j]
				}
				if i == 2 {
					odd[j] += 4*m[1][j] + m[0][j]
				}
			}
			next[i][0] = (even[0] + odd[0]) % mod
			next[i][1] = (even[1] + odd[1] + odd[0]) % mod
			next[i][2] = (even[2] + odd[2] + 2*odd[1] + odd[0]) % mod
		}
		prefix = 2 * prefix % mod
		if (n+1)&mask != 0 {
			power := int64(1)
			for i := 0; i < 3; i++ {
				term := power
				for j := 0; j < 3; j++ {
					next[i][j] = (next[i][j] + term) % mod
					term = term * ones % mod
				}
				power = power * prefix % mod
			}
			prefix++
			ones++
		}
		m = next
	}
	return m[2][2]
}
func main() { fmt.Println(solve(10000000000000000)) }
