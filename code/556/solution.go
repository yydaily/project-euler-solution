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
	coeff := make([]int16, limit+1)
	composite := make([]bool, limit+1)
	for i := range coeff {
		coeff[i] = 1
	}
	for p := 2; p <= limit; p++ {
		if composite[p] {
			continue
		}
		first, second := int16(0), int16(-1)
		if p == 2 {
			first, second = -1, 0
		} else if p%4 == 1 {
			first, second = -2, 1
		}
		for j := p; j <= limit; j += p {
			composite[j] = true
			t := j / p
			if t%p != 0 {
				coeff[j] *= first
			} else if t/p%p != 0 {
				coeff[j] *= second
			} else {
				coeff[j] = 0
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
