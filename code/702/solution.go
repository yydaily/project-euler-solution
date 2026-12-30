package main

import (
	"fmt"
)

// For f(j) = floor(a*j/q), sum 3*f(j), 3*j*f(j) and 3*f(j)*(f(j)+1)/2.
// Keep only the low 64 bits until the final inversion count is formed.
func floorSums(a, q, n uint64) (uint64, uint64, uint64) {
	if n == 0 {
		return 0, 0, 0
	}
	t, b := a/q, a%q
	h := b * n / q
	tri := n * (n + 1) / 2
	u, v, w := floorSums(q, b, h)
	x := 3*n*h - u
	y := 3*tri*h - w
	z := 3*n*(h*(h+1)/2) - v
	return x + 3*t*tri, y + t*tri*(2*n+1),
		z + t*y + t*t*tri*(n-1) + 3*(t*(t+1)/2)*tri
}
func inversions(step, q, length int64) int64 {
	x, y, _ := floorSums(uint64(step), uint64(q), uint64(length))
	return int64((3*y - uint64(2*length+1)*x) / 3)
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
