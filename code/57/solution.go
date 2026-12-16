package main

import (
	"fmt"
	"math/big"
)

func main() {
	p, q := big.NewInt(1), big.NewInt(1)
	threshold, ten := big.NewInt(10), big.NewInt(10)
	count := 0
	for i := 0; i < 1000; i++ {
		// 1 + 1/(1 + p/q) = (p + 2q)/(p + q). This preserves coprimality.
		nextQ := new(big.Int).Add(p, q)
		p.Add(nextQ, q)
		q = nextQ

		// Keep the smallest power of ten strictly above the denominator.
		for q.Cmp(threshold) >= 0 {
			threshold.Mul(threshold, ten)
		}
		if p.Cmp(threshold) >= 0 {
			count++
		}
	}
	fmt.Println(count)
}
