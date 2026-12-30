package main

import (
	"fmt"
)

const mod = 1000000007

// Keep only coefficients of the specified parity.
func section(a, b []int64, odd int) []int64 {
	return productSection(a, b, odd, false)
}

func productSection(a, b []int64, odd int, symmetric bool) []int64 {
	n := len(a)
	out := make([]int64, n)
	for i := range out {
		target := 2*i + odd
		var total int64
		end := min(n, target+1)
		if symmetric {
			end = i
		}
		for j := max(0, target-n+1); j < end; j++ {
			total += a[j] * b[target-j]
			if j%8 == 7 {
				total %= mod
			}
		}
		// Off-diagonal terms in the even coefficients of Q(z) Q(-z) occur twice.
		if symmetric {
			total = 2*(total%mod) + a[i]*b[i]
		}
		out[i] = (total%mod + mod) % mod
	}
	return out
}
func solve(n int, m int64) int64 {
	d := n - 1
	prev, curr := make([]int64, n), make([]int64, n)
	prev[0], curr[0], curr[1] = 1, 1, mod-1
	degree := 3
	if d%2 == 0 {
		curr[2] = mod - 1
		degree = 4
	}
	for ; degree <= d; degree += 2 {
		for i := 0; i <= degree; i++ {
			var shifted int64
			if i >= 2 {
				shifted = curr[i-2]
			}
			prev[i] = (2*curr[i] - shifted - prev[i] + 2*mod) % mod
		}
		prev, curr = curr, prev
	}
	for k := m + 1; k > 0; k /= 2 {
		if k < int64(n-1) {
			n = int(k) + 1
			curr = curr[:n]
			prev = prev[:n]
		}
		neg := append([]int64(nil), curr...)
		for i := 1; i < n; i += 2 {
			neg[i] = -neg[i]
		}
		prev = section(prev, neg, int(k%2))
		curr = productSection(curr, neg, 0, true)
	}
	return prev[0]
}
func main() { fmt.Println(solve(5000, 1e12)) }
