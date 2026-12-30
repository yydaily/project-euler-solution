package main

import (
	"fmt"
	"math"
)

func chiSum(x int64) int64 { return ((x + 1) / 2) & 1 }
func solve(n int64) int64 {
	const mod = 1000000007
	limit := min(n, 20000000)
	odd := (limit + 1) / 2
	m := make([]int32, odd+1)
	for k := int64(1); k <= odd; k++ {
		m[k] = 1
	}
	for p := int64(3); p*p <= limit; p += 2 {
		if m[(p+1)/2] != 1 {
			continue
		}
		for k := (p + 1) / 2; k <= odd; k += p {
			m[k] *= -int32(p)
		}
		for k := (p*p + 1) / 2; k <= odd; k += p * p {
			m[k] = 0
		}
	}
	for k := int64(1); k <= odd; k++ {
		var value int32
		if m[k] > 0 {
			value = 1
		} else if m[k] < 0 {
			value = -1
		}
		// Any missing prime exceeds sqrt(limit) and occurs only once.
		if int64(value*m[k]) != 2*k-1 {
			value = -value
		}
		if k%2 == 0 {
			value = -value
		}
		m[k] = m[k-1] + value
	}
	// Store M(n/i) only for arguments above the sieve limit.
	size := n / (limit + 1)
	large := make([]int64, size+1)
	prefix := func(q, i int64) int64 {
		if q <= limit {
			return int64(m[(q+1)/2])
		}
		return large[i]
	}
	for i := size; i >= 1; i-- {
		x := n / i
		s := int64(math.Sqrt(float64(x)))
		count := (s + 1) / 2
		total := 1 + int64(m[count])*chiSum(s)
		for k := int64(1); k <= count; k++ {
			j := 2*k - 1
			q := x / j
			if k > 1 {
				v := prefix(q, i*j)
				if k%2 == 1 {
					total -= v
				} else {
					total += v
				}
			}
			total -= int64(m[k]-m[k-1]) * chiSum(q)
		}
		large[i] = total
	}
	r := int64(math.Sqrt(float64(n)))
	var ans int64
	for i := int64(1); i <= r; i++ {
		q := n / i
		v := prefix(q, i)
		t := q % mod * (q%mod + 1) / 2 % mod
		ans += int64(m[(i+1)/2]-m[i/2]) * (t * t % mod)
		ans += (v - int64(m[(r+1)/2])) % mod * (i * i * i % mod) % mod
	}
	return (ans%mod + mod) % mod
}
func main() { fmt.Println(solve(1_000_000_000_000)) }
