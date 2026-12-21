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
	cube, sums := []int64{0, 1}, []int64{0, 0}
	for i := int64(2); i*i*i <= n; i++ {
		length := i*i*i - cube[len(cube)-1]
		block := length + prefix(length, cube, sums)
		sums = append(sums, sums[len(sums)-1]+block)
		cube = append(cube, i*i*i)
	}
	return prefix(n, cube, sums)
}

func main() {
	fmt.Println(solve())
}
