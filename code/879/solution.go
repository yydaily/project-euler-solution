package main

import (
	"fmt"
)

func solve(size int) int64 {
	n := size * size
	var middle [16][16]int
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			dx, dy := j/size-i/size, j%size-i%size
			for k := 0; k < n; k++ {
				x, y := k/size-i/size, k%size-i%size
				if x*dy == y*dx && x*(x-dx)+y*(y-dy) < 0 {
					middle[i][j] |= 1 << k
				}
			}
		}
	}
	dp := make([]int64, (1<<n)*n)
	for i := 0; i < n; i++ {
		dp[(1<<i)*n+i] = 1
	}
	var total int64
	for mask := 1; mask < 1<<n; mask++ {
		for i := 0; i < n; i++ {
			ways := dp[mask*n+i]
			if ways == 0 {
				continue
			}
			for j := 0; j < n; j++ {
				bit := 1 << j
				if mask&bit != 0 || middle[i][j]&^mask != 0 {
					continue
				}
				dp[(mask|bit)*n+j] += ways
				total += ways
			}
		}
	}
	return total
}

func main() {
	fmt.Println(solve(4))
}
