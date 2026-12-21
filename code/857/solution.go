package main

import (
	"fmt"
)

func solve(n int) int64 {
	const mod = 1000000007
	const four, five = 750000006, 700000005 // 18/4! and 12/5!
	var a, b, c, d, e, factorial int64 = 1, 0, 0, 0, 0, 1
	for i := 1; i <= n; i++ {
		a, b, c, d, e = (a+b+c+four*d+five*e)%mod, a, b, c, d
		factorial = factorial * int64(i) % mod
	}
	return a * factorial % mod
}

func main() {
	fmt.Println(solve(10000000))
}
