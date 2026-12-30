package main

import "fmt"

const mod int64 = 1000000000

func multiply(a [][]int64, b [][]int64, size int) [][]int64 {
	result := make([][]int64, len(a))
	for i := range result {
		result[i] = make([]int64, size)
	}
	for i, row := range result {
		// Eight products plus one residue fit in a signed 64-bit integer.
		for start := 0; start < size; start += 8 {
			for k := start; k < size && k < start+8; k++ {
				factor := a[i][k]
				if factor == 0 {
					continue
				}
				for j, value := range b[k][:size] {
					row[j] += factor * value
				}
			}
			for j := range row {
				row[j] %= mod
			}
		}
	}
	return result
}

func main() {
	frogs := 20
	choose := make([][]int64, frogs+1)
	for i := range choose {
		choose[i] = make([]int64, frogs+1)
	}
	for n := 0; n < frogs+1; n++ {
		choose[n][0] = 1
		choose[n][n] = 1
		for k := 1; k < n; k++ {
			choose[n][k] = choose[n-1][k-1] + choose[n-1][k]
		}
	}
	id := make([][]int, frogs+1)
	for i := range id {
		id[i] = make([]int, frogs+1)
	}
	states := 0
	for a := 0; a < frogs+1; a++ {
		for b := 0; b < frogs-a+1; b++ {
			id[a][b] = states
			states += 1
		}
	}
	size := states
	full, skip := make([][]int64, size), make([][]int64, size)
	for i := range full {
		full[i] = make([]int64, size)
		skip[i] = make([]int64, size)
	}
	for a := 0; a < frogs+1; a++ {
		for b := 0; b < frogs-a+1; b++ {
			c := frogs - a - b
			src := id[a][b]
			for one := 0; one < a+1; one++ {
				for two := 0; two < a-one+1; two++ {
					dest := id[b+one][c+two]
					var ways int64 = choose[a][one] * choose[a-one][two]
					if b+one == 0 {
						skip[src][dest] = ways
					} else {
						full[src][dest] = ways
					}
				}
			}
		}
	}
	start := id[frogs][0]
	row, missed := [][]int64{make([]int64, size)}, [][]int64{make([]int64, size)}
	row[0][start] = 1
	for steps := int64(1_000_000_000_000 - 1); steps > 0; steps >>= 1 {
		if steps&1 != 0 {
			extra := multiply(row, skip, size)
			missed = multiply(missed, full, size)
			for j := 0; j < size; j++ {
				missed[0][j] = (missed[0][j] + extra[0][j]) % mod
			}
			row = multiply(row, full, size)
		}
		if steps == 1 {
			break
		}
		extra := multiply(full, skip, size)
		skip = multiply(skip, full, size)
		for i := range skip {
			for j := range skip[i] {
				skip[i][j] = (skip[i][j] + extra[i][j]) % mod
			}
		}
		full = multiply(full, full, size)
	}
	fmt.Println((row[0][start] + missed[0][start]) % mod)
}
