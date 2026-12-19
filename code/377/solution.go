package main

import "fmt"

const mod = 1000000000

type matrix [18][18]int64

func multiply(a, b matrix) matrix {
	var c matrix
	for i := 0; i < 18; i++ {
		for k := 0; k < 18; k++ {
			for j := 0; j < 18; j++ {
				c[i][j] = (c[i][j] + a[i][k]*b[k][j]) % mod
			}
		}
	}
	return c
}

func main() {
	// Nine counts followed by nine sums, most recent first.
	var m matrix
	for i := 0; i < 9; i++ {
		m[0][i] = 1
		m[9][i] = int64(i + 1)
		m[9][i+9] = 10
	}
	for i := 1; i < 9; i++ {
		m[i][i-1], m[i+9][i+8] = 1, 1
	}
	var total int64
	for i := 1; i <= 17; i++ {
		square := multiply(m, m)
		fourth := multiply(square, square)
		eighth := multiply(fourth, fourth)
		m = multiply(multiply(eighth, fourth), m)
		// The initial vector has only count(0) = 1.
		total += m[9][0]
	}
	fmt.Printf("%09d\n", total%mod)
}
