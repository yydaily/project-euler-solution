package main

import (
	"fmt"
)

func inversions(step, q, length int64) int64 {
	var total, prefix, r int64
	for j := int64(1); j <= length; j++ {
		r = (r + step) % q
		total += (2*prefix - (j-1)*r) / q
		prefix += r
	}
	return total
}
func inverse(n, q int64) int64 {
	x := int64(1)
	for bit := int64(2); bit < q; bit *= 2 {
		if n*x&bit != 0 {
			x += bit
		}
	}
	return x
}
func solve(n int64) int64 {
	triangles := n * (3*n + 1) / 2
	var total int64
	q := int64(1)
	for q < n {
		pairs := (q - 1) * (q - 2) / 2
		total += triangles - 2*pairs + inversions(n%q, q, q-1)
		q *= 2
	}
	length := 2*n - q + 1
	inv := length - 1 + inversions(inverse(n, q), q, length-1)
	return total + 2*length + length*(length-1)/2 + inv
}
func main() { fmt.Println(solve(123456789)) }
