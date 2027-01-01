package main

import (
	"fmt"
	"sort"
)

func prefix(n int64, cube, sums []int64) int64 {
	var total int64
	for n > 1 {
		i := sort.Search(len(cube), func(i int) bool { return cube[i] > n }) - 1
		n -= cube[i]
		total += sums[i] + n
		cube = cube[:i+1]
	}
	return total
}

func solve() int64 {
	const n int64 = 100000000000000000
	var root, total int64
	for (root+1)*(root+1)*(root+1) <= n {
		root++
	}
	maxGap := 3*root*(root+1) + 1
	cube, sums := []int64{0}, []int64{0}
	for k := int64(1); k <= root; k++ {
		value := k * k * k
		// Prefix queries use only block lengths, never the full upper bound.
		if value <= maxGap {
			cube = append(cube, value)
			sums = append(sums, total)
		}
		length := min(n-value, 3*k*(k+1)+1)
		total += length + prefix(length, cube, sums)
	}
	return total
}

func main() {
	fmt.Println(solve())
}
