package main

import (
	"fmt"
)

const mod = 1000000007

func divisorSum(x, root int64) int64 {
	var total int64
	for i := int64(1); i <= root; i++ {
		q := x / i % mod
		total = (total + i*q + q*(q+1)/2) % mod
	}
	overlap := root * (root + 1) / 2 % mod * root % mod
	return (total + mod - overlap) % mod
}

func solve(r int64) int64 {
	sum := divisorSum(r*r, r) - 4*divisorSum(r*r/4, r/2)
	return (1 + 8*sum + 32*mod) % mod
}
func main() { fmt.Println(solve(100000000)) }
