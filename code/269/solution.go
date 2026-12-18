package main

import "fmt"

type state [3]int

func count(roots ...int) int64 {
	dp := map[state]int64{{}: 1}
	for pos := 0; pos < 16; pos++ {
		next := make(map[state]int64)
		for carry, ways := range dp {
		digits:
			for d := 0; d <= 9; d++ {
				if pos == 0 && d == 0 {
					continue
				}
				var out state
				for i, r := range roots {
					v := carry[i] + d
					if v%r != 0 {
						continue digits
					}
					out[i] = -v / r
				}
				next[out] += ways
			}
		}
		dp = next
	}
	return dp[state{}]
}

func main() {
	// Nonzero last digit is divisible by the product of the distinct roots.
	total := int64(1000000000000000)
	for a := 1; a <= 9; a++ {
		total += count(a)
		for b := a + 1; a*b <= 9; b++ {
			total -= count(a, b)
			for c := b + 1; a*b*c <= 9; c++ {
				total += count(a, b, c)
			}
		}
	}
	fmt.Println(total)
}
