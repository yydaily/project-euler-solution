package main

import (
	"fmt"
	"math"
)

func cubeRoot(n int64) int64 {
	x := int64(math.Cbrt(float64(n)))
	for (x+1)*(x+1)*(x+1) <= n {
		x++
	}
	for x*x*x > n {
		x--
	}
	return x
}
func cubeSum(n int64) int64 {
	// Count a^3*t <= n by fixing each coordinate up to the fourth root.
	var total int64
	i := int64(1)
	for ; i*i*i*i <= n; i++ {
		total += n/(i*i*i) + cubeRoot(n/i)
	}
	return total - (i-1)*(i-1)
}
func visit(primes []int64, start int, bound int64) int64 {
	total := cubeSum(bound)
	for i := start; i < len(primes); i++ {
		p := primes[i]
		fourth := p * p * p * p
		if fourth > bound {
			break
		}
		q := bound / fourth
		total += visit(primes, i+1, q)
		if q >= p {
			total += visit(primes, i+1, q/p)
		}
	}
	return total
}
func solve(n int64) int64 {
	limit := int64(1)
	for (limit+1)*(limit+1)*(limit+1)*(limit+1) <= n {
		limit++
	}
	composite := make([]bool, limit+1)
	var primes []int64
	for p := int64(2); p <= limit; p++ {
		if composite[p] {
			continue
		}
		primes = append(primes, p)
		for j := p * p; j <= limit; j += p {
			composite[j] = true
		}
	}
	return visit(primes, 0, n)
}
func main() { fmt.Println(solve(1000000000000000000)) }
