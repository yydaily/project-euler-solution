package main

import (
	"fmt"
	"math"
)

func chiSum(x int64) int64 { return ((x + 1) / 2) & 1 }
func solve(n int64) int64 {
	const mod = 1000000007
	limit := min(n, 20000000)
	m := make([]int32, limit+1)
	for j := int64(1); j <= limit; j += 2 {
		m[j] = 1
	}
	for p := int64(3); p <= limit; p += 2 {
		if m[p] != 1 {
			continue
		}
		for j := p; j <= limit; j += 2 * p {
			m[j] *= -int32(p)
		}
		for j := p * p; j <= limit; j += 2 * p * p {
			m[j] = 0
		}
	}
	for j := int64(1); j <= limit; j++ {
		var value int32
		if m[j] > 0 {
			value = 1
		} else if m[j] < 0 {
			value = -1
		}
		if j%4 != 1 {
			value = -value
		}
		m[j] = m[j-1] + value
	}
	// Store M(n/i) only for arguments above the sieve limit.
	size := n / (limit + 1)
	large := make([]int64, size+1)
	prefix := func(q, i int64) int64 {
		if q <= limit {
			return int64(m[q])
		}
		return large[i]
	}
	for i := size; i >= 1; i-- {
		x := n / i
		s := int64(math.Sqrt(float64(x)))
		total := 1 + int64(m[s])*chiSum(s)
		for j := int64(1); j <= s; j += 2 {
			q := x / j
			if j > 1 {
				v := prefix(q, i*j)
				if j%4 == 3 {
					total += v
				} else {
					total -= v
				}
			}
			total -= int64(m[j]-m[j-1]) * chiSum(q)
		}
		large[i] = total
	}
	r := int64(math.Sqrt(float64(n)))
	var ans int64
	for i := int64(1); i <= r; i++ {
		q := n / i
		v := prefix(q, i)
		t := q % mod * (q%mod + 1) / 2 % mod
		ans += int64(m[i]-m[i-1]) * (t * t % mod)
		ans += (v - int64(m[r])) % mod * (i * i * i % mod) % mod
	}
	return (ans%mod + mod) % mod
}
func main() { fmt.Println(solve(1_000_000_000_000)) }
