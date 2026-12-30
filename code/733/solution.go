package main

import (
	"fmt"
	"math/bits"
)

func solve(n int) int64 {
	const base = 10000019
	const mod = 1000000007
	masks := make([]uint16, (base+15)/16)
	prefix := make([]int32, len(masks)+1)
	x := 1
	for k := 0; k < n; k++ {
		x = x * 153 % base
		masks[x>>4] |= 1 << (x & 15)
	}
	for i, mask := range masks {
		prefix[i+1] = prefix[i] + int32(bits.OnesCount16(mask))
	}
	size := int(prefix[len(masks)])
	// Interleave count and sum for lengths one, two and three.
	tree := make([][6]int32, size+1)
	var total int64
	x = 1
	for k := 0; k < n; k++ {
		x = x * 153 % base
		block, lower := x>>4, uint16(1<<(x&15)-1)
		r := 1 + int(prefix[block]) + bits.OnesCount16(masks[block]&lower)
		var row [6]int64
		for i := r - 1; i > 0; i -= i & -i {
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
		for i := r; i <= size; i += i & -i {
			for j, v := range row {
				tree[i][j] += int32(v)
				if tree[i][j] >= mod {
					tree[i][j] -= mod
				}
			}
		}
	}
	return total
}
func main() { fmt.Println(solve(1_000_000)) }
