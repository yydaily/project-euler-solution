package main

import (
	"fmt"
)

const mod int64 = 987654321

func power(x, k int64) int64 {
	value := int64(1)
	x = (x + mod) % mod
	for ; k > 0; k >>= 1 {
		if k&1 != 0 {
			value = value * x % mod
		}
		x = x * x % mod
	}
	return value
}
func solve(n int, k int64) int64 {
	// Index i represents the odd part 2*i+1.
	omega := make([]byte, (n+1)/2)
	for p := 3; p <= n; p += 2 {
		if omega[p/2] != 0 {
			continue
		}
		for q := p; q <= n; {
			for j := q / 2; j < len(omega); j += q {
				omega[j]++
			}
			if q > n/p {
				break
			}
			q *= p
		}
	}
	var sg [24]int
	for t := 1; t <= 23; t++ {
		var seen [64]bool
		for a := 1; a < t; a++ {
			for b := 1; b < t; b++ {
				seen[sg[a]^sg[b]] = true
			}
		}
		for seen[sg[t]] {
			sg[t]++
		}
	}
	var count [64]int64
	// For x = 2^a * m with m odd, Omega(x) = a + Omega(m).
	for a, limit := 0, n; limit > 0; a, limit = a+1, limit/2 {
		first := 0
		if a == 0 {
			first = 1
		}
		for i := first; i < (limit+1)/2; i++ {
			count[sg[a+int(omega[i])]]++
		}
	}
	for step := 1; step < 64; step *= 2 {
		for i := 0; i < 64; i += 2 * step {
			for j := i; j < i+step; j++ {
				a, b := count[j], count[j+step]
				count[j], count[j+step] = a+b, a-b
			}
		}
	}
	// Only the zero coefficient of the inverse transform is needed.
	var losing int64
	for _, x := range count {
		losing = (losing + power(x, k)) % mod
	}
	for j := 0; j < 6; j++ {
		losing = (losing + losing%2*mod) / 2
	}
	return (power(int64(n-1), k) + mod - losing) % mod
}
func main() { fmt.Println(solve(10000000, 1000000000000)) }
