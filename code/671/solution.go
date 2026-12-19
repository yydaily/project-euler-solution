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
func block(k, n int64, mode int) int64 {
	w := 1
	if mode == 1 {
		w = 2
	}
	v := 9 * w
	d := v
	if mode != 2 {
		d++
	}
	m := zero(d)
	if mode == 0 {
		m[v][v] = k - 1
		m[0][v] = k - 2
		for i := 0; i < v; i++ {
			m[v][i] = (k - 1) * (k - 2)
		}
	} else if mode == 1 {
		m[v][v], m[0][v], m[1][v] = mod-1, mod-1, mod-1
		for i := 0; i < v; i++ {
			m[v][i] = mod + 2 - k
		}
	}
	for i := 1; i < 9; i++ {
		a, b, x := i/3, i%3, w*i
		if a > 0 && b > 0 {
			for t := 0; t < w; t++ {
				m[x+t][x+t-4*w] = 1
			}
			continue
		}
		for c := 0; c < 3; c++ {
			y, change := w*(3*c+b-1), 0
			if a > 0 {
				y, change = w*(3*(a-1)+c), 1
			}
			switch mode {
			case 0:
				m[x][y] = k - 2
			case 1:
				keep := 1 - change
				m[x+change][y+change] = mod - 1
				m[x+change][y+keep] = mod - 1
				m[x+keep][y+keep] = k - 2
			case 2:
				m[x][y] = mod - 1
			}
		}
	}
	var trace int64
	for i, row := range power(m, n) {
		trace += row[i]
	}
	return trace % mod
}
func inverse(a, b int64) int64 {
	x, y := int64(1), int64(0)
	for b != 0 {
		x, y = y, x-a/b*y
		a, b = b, a%b
	}
	return (x + mod) % mod
}
func solve(k, n int64) int64 {
	rooted := block(k, n, 0) + (k-1)*block(k, n, 1) + (k*k-3*k+1)*block(k, n, 2)
	return rooted % mod * inverse(n%mod, mod) % mod
}
func main() { fmt.Println(solve(10, 10004003002001)) }
