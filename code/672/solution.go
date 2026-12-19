package main

import (
	"fmt"
)

const mod int64 = 1117117717

type matrix [][]int64

func zero(d int) matrix {
	a := make(matrix, d)
	for i := range a {
		a[i] = make([]int64, d)
	}
	return a
}
func multiply(a, b matrix) matrix {
	c := zero(len(a))
	for i := range a {
		for k, x := range a[i] {
			for j, y := range b[k] {
				c[i][j] = (c[i][j] + x*y) % mod
			}
		}
	}
	return c
}
func power(a matrix, n int64) matrix {
	res := zero(len(a))
	for i := range a {
		res[i][i] = 1
	}
	for ; n > 0; n /= 2 {
		if n%2 == 1 {
			res = multiply(res, a)
		}
		a = multiply(a, a)
	}
	return res
}
func solve(k int64) int64 {
	// Only column zero stores S(m), m, g(m+1), 1.
	state := zero(4)
	state[0][0], state[1][0], state[2][0], state[3][0] = 12, 4, 2, 1
	block := power(zero(4), 0)
	for i, digit := range "0431162355" {
		d := int64(digit - '0')
		step := matrix{{7, 21, d, (mod + d*(13-d)/2 - 6) % mod}, {0, 7, 0, d}, {0, 0, 1, 6 - d}, {0, 0, 0, 1}}
		block = multiply(step, block)
		if i >= 2 {
			state = multiply(step, state)
		}
	}
	return multiply(power(block, k/10-1), state)[0][0]
}
func main() { fmt.Println(solve(1000000000)) }
