package main

import (
	"fmt"
)

func solve(n int) int64 {
	const mod = 1000000033
	numerator, paths, hooks, odd, power := int64(1), int64(1), int64(1), int64(1), int64(1)
	var count, total int64
	for layer := 1; layer <= n; layer++ {
		power = 2 * power % mod
		paths = paths * (power - 1) % mod
		odd = odd * int64(2*layer-1) % mod
		numerator = numerator * paths % mod
		for j := 0; j < layer; j++ {
			count++
			numerator = numerator * count % mod
		}
		hooks = hooks * odd % mod
		total = (total*odd + numerator) % mod
	}
	// Divide by the common hook product once.
	for e := mod - 2; e > 0; e >>= 1 {
		if e&1 != 0 {
			total = total * hooks % mod
		}
		hooks = hooks * hooks % mod
	}
	return total
}
func main() { fmt.Println(solve(10000)) }
