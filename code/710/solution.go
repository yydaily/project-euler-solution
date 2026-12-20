package main

import (
	"fmt"
)

func solve() int {
	const mod = 1000000
	prev, older, prefix, total := 1, 0, 1, 1
	for m := 1; ; m++ {
		current := (prefix - older + mod) % mod
		prefix = (prefix + current) % mod
		total = 2 * total % mod
		odd := (total - prefix + mod) % mod
		even := (odd + prev) % mod
		if 2*m > 42 && even == 0 {
			return 2 * m
		}
		if 2*m+1 > 42 && odd == 0 {
			return 2*m + 1
		}
		older, prev = prev, current
	}
}
func main() { fmt.Println(solve()) }
