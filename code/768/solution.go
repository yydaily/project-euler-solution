package main

import (
	"fmt"
)

func multiply(a, b []int64) []int64 {
	c := make([]int64, len(a))
	for i, x := range a {
		for j, y := range b[:len(b)-i] {
			c[i+j] += x * y
		}
	}
	return c
}
func solve(n, m int) int64 {
	x := [6]int{1, 0, -1, -1, 0, 1}
	y := [6]int{0, 1, 1, 0, -1, -1}
	groups := make([][]int64, 25)
	for i := range groups {
		groups[i] = make([]int64, m+1)
	}
	for mask := 0; mask < 64; mask++ {
		u, v, count := 0, 0, 0
		for i := 0; i < 6; i++ {
			if mask>>i&1 != 0 {
				u += x[i]
				v += y[i]
				count++
			}
		}
		if count <= m {
			groups[(u+2)*5+v+2][count]++
		}
	}
	size := 6
	block := groups[12]
	if n%5 == 0 {
		size = 30
		block = make([]int64, m+1)
		for _, poly := range groups {
			square := multiply(poly, poly)
			fifth := multiply(multiply(square, square), poly)
			for j, v := range fifth {
				block[j] += v
			}
		}
	}
	result := make([]int64, m+1)
	result[0] = 1
	for i := 0; i < n/size; i++ {
		result = multiply(result, block)
	}
	return result[m]
}
func main() { fmt.Println(solve(360, 20)) }
