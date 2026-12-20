package main

import (
	"fmt"
)

const mod int64 = 1000000007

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
func solve(digits int64) int64 {
	m := zero(27)
	for i := range m {
		a, b, c := i/9, i/3%3, i%3
		m[i][9*((a+1)%3)+3*b+c] += 4
		m[i][9*((c+1)%3)+3*a+b] += 3
		m[i][9*((b+1)%3)+3*c+a] += 3
	}
	paths := power(m, digits-1)
	var total int64
	for i := range paths {
		twos := 0
		for _, v := range []int{i / 9, i / 3 % 3, i % 3} {
			if v == 2 {
				twos++
			}
		}
		if twos%3 == 0 {
			total += 3 * (paths[18][i] + paths[12][i] + paths[10][i])
		}
	}
	return total % mod
}
func main() { fmt.Println(solve(100000)) }
