package main

import "fmt"

const mod = 100_000_000

type matrix [5][5]int64

func multiply(a, b matrix) matrix {
	var result matrix
	for i := range result {
		for j := range result[i] {
			for k := range a[i] {
				result[i][j] += a[i][k] * b[k][j]
			}
			result[i][j] %= mod
		}
	}
	return result
}

func tours(n int64) int64 {
	// Rows are destination states: 14, (12 or 34), 23, 12|34, 14|23.
	step := matrix{
		{0, 1, 1, 1, 0},
		{2, 0, 0, 0, 2},
		{1, 0, 0, 0, 0},
		{0, 1, 0, 1, 0},
		{1, 0, 0, 0, 1},
	}
	var power matrix
	for i := range power {
		power[i][i] = 1
	}
	for n--; n > 0; n >>= 1 {
		if n&1 != 0 {
			power = multiply(power, step)
		}
		step = multiply(step, step)
	}
	// Start at 14. Only 14 and 14|23 can close a single cycle.
	return (power[0][0] + power[4][0]) % mod
}

func main() { fmt.Println(tours(1_000_000_000_000)) }
