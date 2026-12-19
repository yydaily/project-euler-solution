package main

import (
	"fmt"
	"math"
)

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func solve(n int64) int64 {
	size := int64(math.Sqrt(float64(n))) + 10
	composite := make([]bool, size)
	var primes []int64
	for p := int64(2); p < size; p++ {
		if !composite[p] {
			primes = append(primes, p)
			for i := p * p; i < size; i += p {
				composite[i] = true
			}
		}
	}
	primes = append(primes, size)
	var search func(int64, int64, int) int64
	search = func(a, period int64, start int) int64 {
		// Solve a*r = -3 modulo period for the last prime r.
		g := gcd(a, period)
		if 3%g != 0 {
			return 0
		}
		step, end, lower := period/g, min(n/a, a+4), primes[start]
		var total int64
		if lower <= end {
			u, v, x, y := a/g, step, int64(1), int64(0)
			for v != 0 {
				x, y = y, x-(u/v)*y
				u, v = v, u%v
			}
			first := lower + ((-(3/g)*x-lower)%step+step)%step
			for r := first; r <= end; r += step {
				if (a+3)%(r-1) == 0 && !composite[r] {
					total += a * r
				}
			}
		}
		for j := start; j < len(primes)-1; j++ {
			p := primes[j]
			if p*p > n/a {
				break
			}
			total += search(a*p, period/gcd(period, p-1)*(p-1), j+1)
		}
		return total
	}
	return 3 + search(1, 1, 1)
}
func main() { fmt.Println(solve(1000000000000)) }
