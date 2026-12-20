package main

import (
	"fmt"
)

func solve(n int) int64 {
	const base = 10000019
	const mod = 1000000007
	rank := make([]int32, base)
	x, size := 1, 0
	for k := 0; k < n; k++ {
		x = x * 153 % base
		rank[x] = 1
	}
	for i, r := range rank {
		if r != 0 {
			size++
			rank[i] = int32(size)
		}
	}
	// Interleave count and sum for lengths one, two and three.
	tree := make([][6]int32, size+1)
	var total int64
	x = 1
	for k := 0; k < n; k++ {
		x = x * 153 % base
		var row [6]int64
		for i := int(rank[x]) - 1; i > 0; i -= i & -i {
			for j := range row {
				row[j] += int64(tree[i][j])
			}
		}
		total = (total + row[5] + int64(x)*row[4]) % mod
		for j := 4; j >= 2; j -= 2 {
			row[j] = row[j-2] % mod
			row[j+1] = (row[j-1] + int64(x)*row[j]) % mod
		}
		row[0], row[1] = 1, int64(x)
		for i := int(rank[x]); i <= size; i += i & -i {
			for j, v := range row {
				tree[i][j] = int32((int64(tree[i][j]) + v) % mod)
			}
		}
	}
	return total
}
func main() { fmt.Println(solve(1_000_000)) }
