package main

import "fmt"

func count(n int) int64 {
	if n%2 != 0 {
		return 0
	}
	size := 3
	for i := 0; i < n; i++ {
		size *= 3
	}
	dp, next := make([]int64, size), make([]int64, size)
	dp[0] = 1
	for row := 0; row < n/2; row++ {
		place := 3
		for col := 0; col < n; col++ {
			clear(next)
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
					next[base+v*place] += ways
				case col+1 < n:
					next[base+1+2*place] += ways
					next[base+2+place] += ways
				}
			}
			dp, next = next, dp
			place *= 3
		}
	}
	// Reflect the top half and reverse all arrows to match the same boundary.
	var total int64
	for _, ways := range dp {
		total += ways * ways
	}
	return total
}

func main() { fmt.Println(count(10)) }
