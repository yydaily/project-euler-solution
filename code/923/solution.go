package main

import (
	"fmt"
)

const mod int64 = 1000000007
const W = 64

func catalog(w int) [W + 2][2*W + 1]int64 {
	var freq [W + 2][2*W + 1]int64
	for a := 1; a < w; a++ {
		for b := a; b < w-a; b++ {
			low, high := make([]int, a*b), make([]int, a*b)
			for k := 1; k <= w-a-b; k++ {
				for i := 0; i < a; i++ {
					for j := 0; j < b; j++ {
						z := i*b + j
						r, d := z-1, z-b
						if j == 0 {
							r += b
						}
						if i == 0 {
							d += a * b
						}
						hi, lo := low[r]+1, high[d]-1
						if j == 0 && k == 1 {
							hi = -10000
						}
						if i == 0 && k == 1 {
							lo = 10000
						}
						if hi <= lo {
							v := 0
							if hi > 0 {
								v = hi
							} else if lo < 0 {
								v = lo
							}
							hi, lo = v, v
						}
						if i == a-1 && j == b-1 {
							if hi == lo {
								freq[0][W+lo]++
								if a != b {
									freq[0][W-lo]++
								}
							} else {
								if low[r] != high[r] || low[d] != high[d] || hi < lo+2 {
									panic("unexpected switch")
								}
								freq[hi-lo-1][W+lo+1]++
								if a != b {
									freq[hi-lo-1][W-hi+1]++
								}
							}
						}
						low[z], high[z] = lo, hi
					}
				}
			}
		}
	}
	return freq
}

func choose(n, t int) int64 {
	v := 1
	for j := 1; j <= t; j++ {
		v = v * (n - j + 1) / j
	}
	return int64(v)
}

func solve(m, w int) int64 {
	freq := catalog(w)
	mid := m * W
	dp := make([][]int64, m+1)
	for i := range dp {
		dp[i] = make([]int64, 2*mid+1)
	}
	dp[0][mid] = 1
	var answer int64
	for h := W + 1; h >= 0; h-- {
		for t := m - 1; t >= 0; t-- {
			curr := dp[t]
			for n := t + 1; n <= m; n++ {
				bonus := 0
				if h > 0 && n%2 == 1 {
					bonus = h - 1
				}
				next := make([]int64, 2*mid+1)
				for j, count := range freq[h] {
					if count == 0 {
						continue
					}
					for i := mid - (n-1)*W; i <= mid+(n-1)*W; i++ {
						next[i+j-W+bonus] += curr[i] * count
					}
				}
				ways := choose(n, t)
				for i := mid - n*W; i <= mid+n*W; i++ {
					next[i] %= mod
					if h > 0 {
						dp[n][i] = (dp[n][i] + next[i]*ways) % mod
					} else if n == m && i+t%2 > mid {
						answer += next[i] * ways
					}
				}
				curr = next
			}
		}
	}
	for i := mid + 1 - m%2; i <= 2*mid; i++ {
		answer += dp[m][i]
	}
	return answer % mod
}

func main() {
	fmt.Println(solve(8, 64))
}
