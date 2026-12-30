package main

import (
	"fmt"
)

func finish(x int) int {
	if x == 2 {
		return 2
	}
	if x == 3 {
		return 4
	}
	// y and x-y have identical first squares modulo x.
	size, z := x/2-1, x
	active, seen := make([]int32, size), make([]int32, x+x/4)
	for i := 0; i < size; i++ {
		active[i] = int32(i + 2)
	}
	for size > 1 {
		if z > len(seen) {
			seen = make([]int32, 2*z)
		}
		count := 0
		for _, v := range active[:size] {
			y := int64(v) * int64(v) % int64(z)
			if y > 1 && seen[y] != int32(z) {
				seen[y] = int32(z)
				active[count] = int32(y)
				count++
			}
		}
		size = count
		z++
	}
	if size == 1 {
		y := int64(active[0])
		for y > 1 {
			y = y * y % int64(z)
			z++
		}
	}
	return z
}
func search(low, high, end, best int) int {
	best = max(best, end-high+1)
	if end-low+1 <= best {
		return best
	}
	mid := (low + high) / 2
	best = search(low, mid, finish(mid), best)
	return search(mid+1, high, end, best)
}
func solve(n int) int { return search(2, n, finish(n), 1) }
func main()           { fmt.Println(solve(3000000)) }
