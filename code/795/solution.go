package main

import (
	"fmt"
)

func solve(n int) int64 {
	limit := n / 2
	phi, root := make([]int, limit+1), make([]int, limit+1)
	for i := 1; i <= limit; i++ {
		phi[i], root[i] = i, 1
	}
	for p := 2; p <= limit; p++ {
		if phi[p] != p {
			continue
		}
		for i := p; i <= limit; i += p {
			phi[i] -= phi[i] / p
		}
	}
	for k := 2; k*k <= n; k++ {
		step := k * k
		if k%2 == 0 {
			step /= 2
		}
		for i := step; i <= limit; i += step {
			root[i] = k
		}
	}
	odd := int64((n + 1) / 2)
	total := -odd * odd
	for i := 1; i <= limit; i++ {
		count := int64(limit / i)
		weight := int64(phi[i])
		if i%2 == 0 {
			weight *= 2
		}
		total += weight * int64(root[i]) * (count * (count + 1) / 2)
	}
	return total
}

func main() {
	fmt.Println(solve(12345678))
}
