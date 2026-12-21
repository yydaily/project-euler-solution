package main

import (
	"fmt"
)

const mod int64 = 989898989

func triangle(n int64) int64 {
	if n < 1 {
		return 0
	}
	return n * (n + 1) / 2
}

func solve(m int64) int64 {
	powers, zero, one := make([]int64, m+1), make([]int64, m+2), make([]int64, m+2)
	powers[0] = 1
	for i := int64(1); i <= m; i++ {
		powers[i] = 2 * powers[i-1] % mod
	}
	total := triangle(m - 1)
	for l := int64(1); l < m; l++ {
		total = (total + powers[l]*triangle(m-l-1)) % mod
	}
	zero[0], one[0] = 1, 1
	for s := int64(1); s < m-1; s++ {
		carry := 1 - s%2
		target := (s + 1 - 3*carry) / 2
		ways := zero[target]
		if carry == 1 {
			ways = one[target]
		}
		var weight int64
		for d := int64(1); d < m-s; d++ {
			r := m - s - d - 1
			count := 2*triangle(r+1-carry) + (r+1)*(r+1) - triangle(r-d+carry)
			weight = (weight + powers[d-1]*count) % mod
		}
		total = (total + weight*ways) % mod
		for i := s; i >= 0; i-- {
			a, b := zero[i], int64(0)
			if i > 0 {
				b = one[i-1]
			}
			zero[i] = (3*a + b) % mod
			one[i] = (a + 3*b) % mod
		}
	}
	return 6 * total % mod
}

func main() {
	fmt.Println(solve(9898))
}
