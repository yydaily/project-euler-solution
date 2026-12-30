package main

import (
	"fmt"
)

const mod = 1000000007

func power(a, e int64) int64 {
	result := int64(1)
	for ; e > 0; e /= 2 {
		if e%2 == 1 {
			result = result * a % mod
		}
		a = a * a % mod
	}
	return result
}
func solve(k, n int64) int64 {
	work := make([]int32, k+1)
	var primes [][2]int64
	work[1] = 1
	exponent := (n + 1) % (mod - 1)
	total, choose := int64(0), int64(1)
	var t int64
	for j := int64(0); j < k; j++ {
		value := int64(work[j])
		if j >= 2 {
			// Future slots contain powers, earlier slots contain inverses.
			if value == 0 {
				value = power(j, exponent)
				if j*j < k {
					primes = append(primes, [2]int64{j, value})
				}
			}
			for _, entry := range primes {
				p, w := entry[0], entry[1]
				if p*j >= k {
					break
				}
				work[p*j] = int32(value * w % mod)
				if j%p == 0 {
					break
				}
			}
			work[j] = mod - int32((mod/j)*int64(work[mod%j])%mod)
		}
		if j > 0 {
			choose = choose * (k + 2 - j) % mod * int64(work[j]) % mod
		}
		words := int64(1)
		if j == 1 {
			words = (n + 1) % mod
		} else if j >= 2 {
			words = (value - 1) * int64(work[j-1]) % mod
		}
		signedTerm := choose
		if (k-j)%2 != 0 {
			signedTerm = -choose
		}
		if j == 0 {
			t++
		}
		t = (t + signedTerm + mod) * 500000004 % mod
		weight := 1 - t
		total += weight * words % mod
	}
	return (total%mod + mod) % mod
}
func main() { fmt.Println(solve(10000000, 1e12)) }
