package main

import (
	"fmt"
)

func power(n int, mod int64) int64 {
	result, base := int64(1), int64(10)
	for n > 0 {
		if n%2 == 1 {
			result = result * base % mod
		}
		base = base * base % mod
		n /= 2
	}
	return result
}

func solve(n int) int64 {
	var sum int64
	for k := n/2 + 1; k <= n; k++ {
		residue := power(n, 10*int64(k))
		// One residue covers k and all its successive exact halvings.
		for d := k; ; d /= 2 {
			sum += residue / int64(d) % 10
			if d%2 == 1 {
				break
			}
		}
	}
	return sum
}

func main() {
	fmt.Println(solve(10000000))
}
