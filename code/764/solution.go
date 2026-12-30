package main

import (
	"fmt"
)

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}
func fourth(x int64) int64 { return x * x * x * x }
func solve(n int64) int64 {
	const mod int64 = 1000000000
	var limit, total int64
	for fourth(limit+1) <= 2*n {
		limit++
	}
	mu, odd, allB := make([]int64, limit+2), make([]int64, limit+1), make([]int64, limit+1)
	mu[1] = 1
	for d := int64(1); d <= limit; d += 2 {
		if mu[d] == 0 {
			continue
		}
		for j := 3 * d; j <= limit; j += 2 * d {
			mu[j] -= mu[d]
		}
		// Prefix sums on all multiples and on odd multiples of d.
		hi := limit / d
		last := (hi + 1) / 2
		for i := int64(1); i <= hi; i++ {
			v := fourth(i * d)
			allB[i] = allB[i-1] + v%mod
			if i%2 != 0 {
				odd[(i+1)/2] = odd[i/2] + (v-1)/8%mod
			}
		}
		split := int64(0)
		for a := d; a <= limit; a += 2 * d {
			u := fourth(a)
			lo := (a/d + 1) / 2
			for last > lo && u+fourth((2*last-1)*d) > 2*n {
				last--
			}
			if last > lo {
				part := (last - lo) * (3*((u-1)/8%mod) + 1 + a*d*(last+lo))
				part += 5 * (odd[last] - odd[lo])
				total += mu[d] * part
			}
			for hi > 0 && 4*(u+4*fourth(hi*d)) > n {
				hi--
			}
			if hi > 0 {
				for split < hi && 4*fourth((split+1)*d) < u {
					split++
				}
				k := split
				if k > hi {
					k = hi
				}
				part := (3*hi+2*k)*(u%mod) + 20*allB[hi] - 8*allB[k]
				part += 2 * a * d * hi * (hi + 1)
				total += mu[d] * part
			}
			total %= mod
			if hi == 0 && last <= lo {
				break
			}
		}
	}
	return (total + mod) % mod
}
func main() { fmt.Println(solve(10000000000000000)) }
