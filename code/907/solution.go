package main

import (
	"fmt"
)

const mod int64 = 1000000007

type row [8]int64

func multiply(a, b row) row {
	rule := row{-1, 1, -3, 4, -4, 5, -3, 2}
	var t [15]int64
	for i, u := range a {
		for j, v := range b {
			t[i+j] = (t[i+j] + u*v) % mod
		}
	}
	for k := 14; k >= 8; k-- {
		for j, v := range rule {
			t[k-8+j] = (t[k-8+j] + v*t[k] + 4*mod) % mod
		}
	}
	var result row
	copy(result[:], t[:8])
	return result
}

func solve(n int) int64 {
	start := row{2, 6, 12, 16, 22, 36, 58, 82}
	acc, x := row{1}, row{0, 1}
	for e := n - 2; e > 0; e /= 2 {
		if e%2 == 1 {
			acc = multiply(acc, x)
		}
		x = multiply(x, x)
	}
	var answer int64
	for i, c := range acc {
		answer += c * start[i]
	}
	return answer % mod
}

func main() {
	fmt.Println(solve(10000000))
}
