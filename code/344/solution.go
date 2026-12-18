package main

import "fmt"

func binom(n int, mod int64) []int64 {
	row := make([]int64, n+1)
	row[0] = 1
	for i := 1; i <= n; i++ {
		for j := i; j > 0; j-- {
			row[j] = (row[j] + row[j-1]) % mod
		}
	}
	return row
}
func countGaps(total, active, free int, mod int64) int64 {
	size := active + free
	left, right := binom(active, mod), binom(free, mod)
	choices, dp := make([]int64, size+1), make([]int64, size+1)
	for a := 0; a <= active; a += 2 {
		for b := 0; b <= free; b++ {
			choices[a+b] = (choices[a+b] + left[a]*right[b]) % mod
		}
	}
	dp[0] = 1
	for ; total > 0; total /= 2 {
		next := make([]int64, size+1)
		for carry, ways := range dp {
			for ones := (total ^ carry) & 1; ones <= size; ones += 2 {
				dest := (carry + ones) / 2
				next[dest] = (next[dest] + ways*choices[ones]) % mod
			}
		}
		dp = next
	}
	return dp[0]
}

// For even c, the first gap is active.
func wins(n, c int, mod int64) int64 {
	gaps, k := n-c-1, c/2+1
	all := int64(c+1) * countGaps(gaps, 0, 2*k, mod)
	ordinary := countGaps(gaps, k, k, mod)
	shifted := countGaps(gaps+1, k, k, mod) - countGaps(gaps+1, k-1, k, mod)
	return ((all-ordinary-int64(c-1)*shifted)%mod + mod) % mod
}
func main() {
	const p, q = 1000003, 1000033
	a, b := wins(1000000, 100, p), wins(1000000, 100, q)
	// 233341 is the inverse of p modulo q.
	fmt.Println(a + p*(((b-a+q)*233341)%q))
}
