package main

import (
	"fmt"
	"math"
)

func root(n int64) int64 {
	x := int64(math.Sqrt(float64(n)))
	for x+1 <= n/(x+1) {
		x++
	}
	for x > 0 && x > n/x {
		x--
	}
	return x
}
func cube(n int64) int64 { return n * n * n }

func cubeRoot(n int64) int64 {
	x := int64(math.Cbrt(float64(n)))
	for x+1 <= n/(x+1)/(x+1) {
		x++
	}
	for x > 0 && x > n/x/x {
		x--
	}
	return x
}

func pairs(n int64) int64 {
	// At least one coordinate is at most the fifth root of n.
	var total int64
	i := int64(2)
	for ; cube(i) <= n/i/i; i++ {
		total += root(n/cube(i)) + cubeRoot(n/i/i) - 2
	}
	return total - (i-2)*(i-2)
}

func solve(n int64) int64 {
	var total int64
	limit := cubeRoot(root(n))
	mu := make([]int64, limit+1)
	for i := range mu {
		mu[i] = 1
	}
	composite := make([]bool, limit+1)
	for p := int64(2); p <= limit; p++ {
		if composite[p] {
			continue
		}
		total-- // Exclude squares of prime cubes.
		for i := p; i <= limit; i += p {
			composite[i] = true
			mu[i] = -mu[i]
		}
		for i := p * p; i <= limit; i += p * p {
			mu[i] = 0
		}
	}
	for k := int64(1); k <= limit; k++ {
		if mu[k] == 0 {
			continue
		}
		c := cube(k)
		count := pairs(n / c / c)
		if k > 1 {
			count--
		} // Combine the t=1 term with the cube-multiple count.
		total += mu[k] * count
	}
	return total
}
func main() { fmt.Println(solve(9e18)) }
