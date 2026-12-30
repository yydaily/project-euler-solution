package main

import "fmt"

const dim = 8
const mod int64 = 1000000000

type matrix [][]int64
type cubic [dim][dim][dim]int64

func zeros(cols int) matrix {
	a := make(matrix, dim)
	for i := range a {
		a[i] = make([]int64, cols)
	}
	return a
}

func multiply(a, b matrix) matrix {
	result := zeros(len(b[0]))
	for i, row := range a {
		for j := range b[0] {
			// Eight products of residues fit in a signed 64-bit accumulator.
			for k, v := range row {
				result[i][j] += v * b[k][j]
			}
			result[i][j] %= mod
		}
	}
	return result
}

// Substitute the last factor and move it to the front.
func substitute(coeff *cubic, mat matrix) cubic {
	var result cubic
	for i := range coeff {
		for j := range coeff[i] {
			for r := 0; r < dim; r++ {
				var sum int64
				for k, v := range coeff[i][j] {
					sum += v * mat[k][r]
				}
				result[r][i][j] = sum % mod
			}
		}
	}
	return result
}

func solve(limit int64) int64 {
	initial := [dim]int64{1, 1, 1, 2, 6, 14, 28, 56}
	step, mat := zeros(dim), zeros(dim)
	for i := 0; i < dim-1; i++ {
		step[i][i+1] = 1
	}
	step[7] = []int64{mod - 1, mod - 1, 0, 1, 1, 2, mod - 1, 2}
	for i := range mat {
		mat[i][i] = 1
	}
	var coeff cubic

	bit := int64(1)
	for bit <= limit/2 {
		bit <<= 1
	}
	for ; bit != 0; bit >>= 1 {
		// Two equal blocks contribute P(x) + P(mat*x).
		shifted := coeff
		for t := 0; t < 3; t++ {
			shifted = substitute(&shifted, mat)
		}
		mat = multiply(mat, mat)
		for i := range coeff {
			for j := range coeff[i] {
				for k := range coeff[i][j] {
					sum := coeff[i][j][k] + shifted[i][j][k]
					if limit&bit != 0 {
						sum += mat[0][i] * mat[0][j] % mod * mat[0][k]
					}
					coeff[i][j][k] = sum % mod
				}
			}
		}
		if limit&bit != 0 {
			mat = multiply(step, mat)
		}
	}
	var total int64
	for i, x := range initial {
		for j, y := range initial {
			for k, z := range initial {
				total += coeff[i][j][k] * x * y * z
			}
		}
	}
	return total % mod
}

func main() { fmt.Println(solve(100000000000000)) }
