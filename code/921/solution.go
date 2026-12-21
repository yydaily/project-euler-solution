package main

import (
	"fmt"
)

const mod int64 = 398874989
const root int64 = 326226736
const width = 20000

func powers(base int64) func(int64) int64 {
	var lo, hi [width]int64
	lo[0], hi[0] = 1, 1
	for i := 1; i < width; i++ {
		lo[i] = lo[i-1] * base % mod
	}
	step := lo[width-1] * base % mod
	for i := 1; i < width; i++ {
		hi[i] = hi[i-1] * step % mod
	}
	return func(e int64) int64 { return hi[e/width] * lo[e%width] % mod }
}

func fifth(x int64) int64 {
	y := x * x % mod
	return y * y % mod * x % mod
}

func solve(m int) int64 {
	pos, neg := powers(root+2), powers(root-2)
	var prev, e, total int64 = 5, 5, 0
	for i := 2; i <= m; i++ {
		x, y := pos(e), neg(e)
		p := (x + y) * 271947667 % mod
		q := (x - y + mod) * ((mod + 1) / 2) % mod
		total += fifth(p) + fifth(q)
		prev, e = e, prev*e%(mod-1)
	}
	return total % mod
}

func main() {
	fmt.Println(solve(1618034))
}
