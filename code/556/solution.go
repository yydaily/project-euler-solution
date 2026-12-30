package main

import (
	"fmt"
	"math"
)

func lattice(x int64) int64 {
	r := int64(math.Sqrt(float64(x / 2)))
	var total int64
	for a := int64(1); a <= r; a++ {
		total += int64(math.Sqrt(float64(x - a*a)))
	}
	return 2*total - r*r + int64(math.Sqrt(float64(x)))
}
func solve(n int64) int64 {
	limit := int(math.Sqrt(float64(n)))
	// Each composite is built once with its least prime factor.
	coeff := make([]int8, limit+1)
	for i := range coeff {
		coeff[i] = -128
	}
	var primes []int
	coeff[1] = 1
	for i := 2; i <= limit; i++ {
		if coeff[i] == -128 {
			coeff[i] = 0
			if i == 2 {
				coeff[i] = -1
			} else if i%4 == 1 {
				coeff[i] = -2
			}
			if int64(i)*int64(i) <= int64(limit) {
				primes = append(primes, i)
			}
		}
		for _, p := range primes {
			j := i * p
			if j > limit {
				break
			}
			if i%p != 0 {
				coeff[j] = coeff[i] * coeff[p]
			} else {
				t := i / p
				if t%p == 0 || p == 2 {
					coeff[j] = 0
				} else if p%4 == 1 {
					coeff[j] = coeff[t]
				} else {
					coeff[j] = -coeff[t]
				}
				break
			}
		}
	}
	var total, last, points int64
	for d := int64(1); d <= int64(limit); d++ {
		if coeff[d] == 0 {
			continue
		}
		x := n / (d * d)
		if x != last {
			last, points = x, lattice(x)
		}
		total += int64(coeff[d]) * points
	}
	return total
}
func main() { fmt.Println(solve(100000000000000)) }
