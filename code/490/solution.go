package main

import "fmt"

const dim = 121
const mod int64 = 1000000000

type matrix [][]int64

func zeros(cols int) matrix {
	a := make(matrix, dim)
	for i := range a {
		a[i] = make([]int64, cols)
	}
	return a
}
func multiply(a, b matrix) matrix {
	result := zeros(len(b[0]))
	// Eight products of residues fit in a signed 64-bit accumulator.
	for i, row := range a {
		for k, v := range row {
			for j, w := range b[k] {
				result[i][j] += v * w
			}
			if k%8 == 7 || k == dim-1 {
				for j := range result[i] {
					result[i][j] %= mod
				}
			}
		}
	}
	return result
}
func solve(limit int64) int64 {
	initial := [8]int64{1, 1, 1, 2, 6, 14, 28, 56}
	// The eight-term recurrence comes from the three-stone frontier.
	var form [8][8]int64
	for i := 0; i < 7; i++ {
		form[i][i+1] = 1
	}
	form[7] = [8]int64{-1, -1, 0, 1, 1, 2, -1, 2}
	mat, state := zeros(dim), zeros(1)
	mat[0][0], mat[0][1] = 1, 1 // accumulate the first cube
	var id [8][8][8]int
	count := 0
	for i := 0; i < 8; i++ {
		for j := i; j < 8; j++ {
			for k := j; k < 8; k++ {
				count++
				id[i][j][k], id[i][k][j], id[j][i][k] = count, count, count
				id[j][k][i], id[k][i][j], id[k][j][i] = count, count, count
				state[count][0] = initial[i] * initial[j] * initial[k]
			}
		}
	}
	// Expand the product of three linear forms in the cubic basis.
	for i := 0; i < 8; i++ {
		for j := i; j < 8; j++ {
			for k := j; k < 8; k++ {
				row := mat[id[i][j][k]]
				for a, x := range form[i] {
					for b, y := range form[j] {
						for c, z := range form[k] {
							row[id[a][b][c]] += x * y * z
						}
					}
				}
				for col, v := range row {
					if v < 0 {
						row[col] += mod
					}
				}
			}
		}
	}
	for ; limit > 0; limit >>= 1 {
		if limit&1 != 0 {
			state = multiply(mat, state)
		}
		if limit > 1 {
			mat = multiply(mat, mat)
		}
	}
	return state[0][0]
}
func main() { fmt.Println(solve(100000000000000)) }
