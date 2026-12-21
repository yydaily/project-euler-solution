package main

import (
	"fmt"
)

func solve(n int) int64 {
	const mod int64 = 900497239
	if n < 2 {
		return 0
	}
	var older, last, sum, power int64 = 0, 2, 2, 2
	for m := 3; m <= n; m++ {
		block := (8*older + power*(2*power+4)) % mod
		sum = (sum + block) % mod
		older, last = last, block
		power = 2 * power % mod
	}
	return sum
}

func main() {
	fmt.Println(solve(10000))
}
