package main

import (
	"fmt"
	"math/bits"
)

var memo [1024]*[25]float64

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func expected(bottom, top int) *[25]float64 {
	key := bottom*32 + top
	if memo[key] != nil {
		return memo[key]
	}
	values := new([25]float64)
	if top == 31 {
		return values
	}
	carrying := bits.OnesCount(uint(bottom))+bits.OnesCount(uint(top)) == 4
	var rows [25][26]float64
	for i := 0; i < 25; i++ {
		bit := 1 << (i % 5)
		// Picking up and dropping change the state without taking a step.
		if !carrying && i >= 20 && bottom&bit != 0 {
			rows[i][i] = 1
			rows[i][25] = expected(bottom^bit, top)[i]
		} else if carrying && i < 5 && top&bit == 0 {
			rows[i][i] = 1
			rows[i][25] = expected(bottom, top|bit)[i]
		} else {
			for j := 0; j < 25; j++ {
				if abs(i/5-j/5)+abs(i%5-j%5) == 1 {
					rows[i][j] = -1
					rows[i][i]++
				}
			}
			rows[i][25] = rows[i][i]
		}
	}
	// Neighbors differ by at most five positions in row-major order.
	for i := 0; i < 25; i++ {
		for j := i + 1; j <= i+5 && j < 25; j++ {
			factor := rows[j][i] / rows[i][i]
			for k := i + 1; k <= i+5 && k < 25; k++ {
				rows[j][k] -= factor * rows[i][k]
			}
			rows[j][25] -= factor * rows[i][25]
		}
	}
	for i := 24; i >= 0; i-- {
		v := rows[i][25]
		for j := i + 1; j <= i+5 && j < 25; j++ {
			v -= rows[i][j] * values[j]
		}
		values[i] = v / rows[i][i]
	}
	memo[key] = values
	return values
}

func main() { fmt.Printf("%.6f\n", expected(31, 0)[12]) }
