package main

import (
	"fmt"
)

const mod int64 = 1000000007

func independent(first, peak, last int) int64 {
	if first < 1 || last > peak {
		return 1
	}
	width := first
	dp := make([]int64, 1<<width)
	for m := range dp {
		if m&(m<<1) == 0 {
			dp[m] = 1
		}
	}
	// Mirror the two halves around their common middle row.
	steps := 2*peak - first - last
	if first == last {
		steps = peak - first
	}
	for step := 1; step <= steps; step++ {
		// Sum dp over every subset of each available mask.
		for bit := 1; bit < len(dp); bit *= 2 {
			for m := range dp {
				if m&bit != 0 {
					dp[m] += dp[m^bit]
				}
			}
		}
		next := width - 1
		if step <= peak-first {
			next = width + 1
		}
		row := make([]int64, 1<<next)
		for m := range row {
			if m&(m<<1) != 0 {
				continue
			}
			blocked := m | (m << 1)
			if next > width {
				blocked = m | (m >> 1)
			}
			row[m] = dp[(len(dp)-1)&^blocked] % mod
		}
		dp, width = row, next
	}
	var sum int64
	for _, v := range dp {
		if first == last {
			v = v * v % mod
		}
		sum += v
	}
	return sum % mod
}

var memo [11][11]int64

func peel(u, v int) int64 {
	if memo[u][v] != 0 {
		return memo[u][v]
	}
	if v == 0 {
		memo[u][v] = independent(u, 2*u-1, u)
		return memo[u][v]
	}
	var total int64
	if u == 1 && v == 1 {
		total = 1
	}
	for w := 0; w < u; w++ {
		corner := independent(u-2, u-2, w)
		term := peel(v, w)
		for i := 0; i < 6; i++ {
			term = term * corner % mod
		}
		total += term
	}
	memo[u][v] = total % mod
	return memo[u][v]
}

func solve(n int) int64 {
	total := 2 * peel(n, n)
	if n == 1 {
		total--
	}
	return total % mod
}

func main() {
	fmt.Println(solve(10))
}
