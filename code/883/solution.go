package main

import (
	"fmt"
)

func sector(limit int64) int64 {
	x := int64(1)
	for x*x <= limit {
		x++
	}
	y, count := x-1, int64(0)
	for i := int64(1); i < x; i++ {
		for i*i+i*y+y*y > limit {
			y--
		}
		count += y + 1
	}
	return count
}

func solve(n int) int64 {
	weights := make([]int32, n+1)
	for i := range weights {
		weights[i] = 1
	}
	for p := 2; p <= n; p++ {
		if weights[p] == 1 {
			for j := p; j <= n; j += p {
				weights[j] *= 2
			}
		}
	}
	square := int64(n) * int64(n)
	total := sector(square)
	for i := 2; i <= n; i++ {
		limit := square / (int64(i) * int64(i))
		if i%3 != 1 {
			limit /= 3
		}
		total += 3 * int64(weights[i]) * sector(limit)
	}
	return 2 * total
}

func main() {
	fmt.Println(solve(2000000))
}
