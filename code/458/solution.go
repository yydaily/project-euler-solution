package main

import "fmt"

const mod = 1000000000

type row [6]int64
type matrix [6]row

func apply(a row, b matrix) row {
	var c row
	for j := range c {
		for k, v := range a {
			c[j] = (c[j] + v*b[k][j]) % mod
		}
	}
	return c
}

func solve(n int64) int64 {
	if n == 0 {
		return 1
	}
	state := row{7}
	var step matrix
	for i := range step {
		for j := 0; j <= i; j++ {
			step[i][j] = 1
		}
		if i < 5 {
			step[i][i+1] = int64(6 - i)
		}
	}
	for n--; n > 0; n >>= 1 {
		if n&1 != 0 {
			state = apply(state, step)
		}
		var square matrix
		for i, r := range step {
			square[i] = apply(r, step)
		}
		step = square
	}
	var total int64
	for _, x := range state {
		total += x
	}
	return total % mod
}

func main() { fmt.Printf("%09d\n", solve(1000000000000)) }
