package main

import "fmt"

func solve(n int64) int64 {
	const mod = 1000000000
	var top, total int64 = 1, 0
	for top <= n/2 {
		// Reversing the complete block gives every odd number below 2*top.
		total = (total + (top%mod)*(top%mod)) % mod
		top *= 2
	}
	count := n - top + 1
	total = (total + count) % mod
	for bit := int64(1); bit < top; bit *= 2 {
		ones := count/(2*bit)*bit + max(0, count%(2*bit)-bit)
		total = (total + (ones%mod)*(top/bit%mod)) % mod
	}
	return total
}

func main() {
	n := int64(1)
	for i := 0; i < 37; i++ {
		n *= 3
	}
	fmt.Printf("%09d\n", solve(n))
}
