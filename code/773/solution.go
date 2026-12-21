package main

import (
	"fmt"
)

func prime(p int64) bool {
	for d := int64(3); d*d <= p; d += 2 {
		if p%d == 0 {
			return false
		}
	}
	return true
}
func solve(k int) int64 {
	const mod int64 = 1000000007
	product, phi := int64(1), int64(1)
	w := [4]int64{1}
	for p := int64(7); k > 0; p += 10 {
		if !prime(p) {
			continue
		}
		k--
		product = product * p % mod
		phi = phi * (p - 1) % mod
		last := w[3]
		for i := 3; i > 0; i-- {
			w[i] = (w[i] - w[i-1] + mod) % mod
		}
		w[0] = (w[0] - last + mod) % mod
	}
	correction := 2*w[0] - 4*w[1] - 2*w[2] + 4*w[3]
	return product * ((5*phi + correction + 6*mod) % mod) % mod
}
func main() { fmt.Println(solve(97)) }
