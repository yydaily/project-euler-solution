package main

import (
	"fmt"
)

const mod int64 = 1000004321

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
func solve(n int64) int64 {
	m := zero(10)
	for i := 0; i < 9; i++ {
		m[9][i] = 6
	}
	m[9][9] = 3
	m[0][9] = 2
	for i := 1; i < 9; i++ {
		a, b := i/3, i%3
		if a > 0 && b > 0 {
			m[i][i-4] = 1
		} else {
			for c := 0; c < 3; c++ {
				if a > 0 {
					m[i][3*(a-1)+c] = 2
				} else {
					m[i][3*c+b-1] = 2
				}
			}
		}
	}
	var ans int64
	for i, row := range power(m, n-1) {
		ways := int64(12)
		if i == 9 {
			ways = 4
		}
		ans += ways * (row[0] + row[9])
	}
	return ans % mod
}
func main() { fmt.Println(solve(10000000000000000)) }
