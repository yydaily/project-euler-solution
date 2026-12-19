package main

import (
	"fmt"
)

func solve(limit int) int64 {
	const mod = 1000000007
	// Low bits count distinct primes. Bit 4 flags a squared divisor.
	flags := make([]byte, limit+1)
	for p := 2; p <= limit; p++ {
		if flags[p] != 0 {
			continue
		}
		for i := p; i <= limit; i += p {
			flags[i]++
		}
		if p <= limit/p {
			for i := p * p; i <= limit; i += p * p {
				flags[i] |= 16
			}
		}
	}
	n := int64(limit) * int64(limit)
	var c [16]int64
	for d := int64(1); d <= int64(limit); d++ {
		k := flags[d]
		if k < 16 {
			c[k] += n / (d * d)
		}
	}
	for j := 15; j > 0; j-- {
		choose := 1
		for i := j - 1; i >= 0; i-- {
			choose = choose * (i + 1) / (j - i)
			c[i] -= int64(choose) * c[j]
		}
	}
	product := int64(1)
	for _, v := range c {
		if v > 0 {
			product = product * (v % mod) % mod
		}
	}
	return product
}
func main() { fmt.Println(solve(100000000)) }
