package main

import "fmt"

func count(n int) int64 {
	size := 3
	for i := 0; i < n; i++ {
		size *= 3
	}
	dp := make([]int64, size)
	dp[0] = 1
	for row := 0; row < n; row++ {
		place := 3
		for col := 0; col < n; col++ {
			next := make([]int64, size)
			for key, ways := range dp {
				if ways == 0 {
					continue
				}
				left, top := key%3, key/place%3
				base := key - left - top*place
				switch {
				case left != 0 && top != 0:
					if left != top {
						next[base] += ways
					}
				case left+top != 0:
					v := left + top
					if col+1 < n {
						next[base+v] += ways
					}
					if row+1 < n {
						next[base+v*place] += ways
					}
				case col+1 < n && row+1 < n:
					next[base+1+2*place] += ways
					next[base+2+place] += ways
				}
			}
			dp = next
			place *= 3
		}
	}
	return dp[0]
}

func main() { fmt.Println(count(10)) }
