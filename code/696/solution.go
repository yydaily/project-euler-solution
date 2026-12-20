package main

import (
	"fmt"
)

const mod int64 = 1000000007

func advance(mask, copies int) int {
	result := 0
	for state := 0; state < 18; state++ {
		if mask&(1<<state) == 0 {
			continue
		}
		a, b, used := state/6, state/2%3, state%2
		for pair := 0; pair <= 1-used; pair++ {
			left := copies - a - b - 2*pair
			if left >= 0 {
				result |= 1 << (6*b + 2*(left%3) + used + pair)
			}
		}
	}
	return result
}
func table(rows, cols int) [][]int64 {
	t := make([][]int64, rows)
	for i := range t {
		t[i] = make([]int64, cols)
	}
	return t
}
func oneSuit(n, m int) []int64 {
	masks := []int{1}
	var moves [][5]int
	for i := 0; i < len(masks); i++ {
		var row [5]int
		for c := 0; c <= 4; c++ {
			dest := advance(masks[i], c)
			if dest == 0 {
				row[c] = -1
				continue
			}
			j := 0
			for j < len(masks) && masks[j] != dest {
				j++
			}
			if j == len(masks) {
				masks = append(masks, dest)
			}
			row[c] = j
		}
		moves = append(moves, row)
	}
	dp, sample := table(len(masks), m+1), table(m+1, m+1)
	dp[0][0] = 1
	for length := 1; length <= 2*m; length++ {
		next := table(len(masks), m+1)
		for i, row := range moves {
			for c, j := range row {
				if j < 0 {
					continue
				}
				for k := c; k <= m; k++ {
					next[j][k] = (next[j][k] + dp[i][k-c]) % mod
				}
			}
		}
		dp = next
		if length < m && length != n {
			continue
		}
		out := sample[max(0, length-m)]
		for i, mask := range masks {
			if mask&3 != 0 {
				for k, v := range dp[i] {
					out[k] = (out[k] + v) % mod
				}
			}
		}
		if length == n {
			return out
		}
	}
	// Newton interpolation from lengths m through 2m.
	ans, inv := make([]int64, m+1), make([]int64, m+2)
	inv[1] = 1
	for i := int64(2); i <= int64(m+1); i++ {
		inv[i] = mod - mod/i*inv[mod%i]%mod
	}
	weight := int64(1)
	for j := 0; j <= m; j++ {
		for k := range ans {
			ans[k] = (ans[k] + weight*sample[0][k]) % mod
		}
		for i := 0; i < m-j; i++ {
			for k := range ans {
				sample[i][k] = (sample[i+1][k] - sample[i][k] + mod) % mod
			}
		}
		weight = weight * int64(n-m-j) % mod * inv[j+1] % mod
	}
	return ans
}
func multiply(a, b []int64) []int64 {
	out := make([]int64, len(a))
	for i := range out {
		for j := 0; j <= i; j++ {
			out[i] = (out[i] + a[j]*b[i-j]) % mod
		}
	}
	return out
}
func solve(n, suits, t int) int64 {
	counts := oneSuit(n, 3*t+2)
	base, result := make([]int64, t+1), make([]int64, t+1)
	for i := range base {
		base[i] = counts[3*i]
		result[i] = counts[3*i+2]
	}
	for e := suits - 1; e > 0; e /= 2 {
		if e%2 == 1 {
			result = multiply(result, base)
		}
		base = multiply(base, base)
	}
	return int64(suits) * result[t] % mod
}
func main() { fmt.Println(solve(100000000, 100000000, 30)) }
