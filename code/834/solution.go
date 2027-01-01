package main

import (
	"fmt"
)

func solve(limit int) int64 {
	spf := make([]int, limit+1)
	for p := 3; p <= limit; p += 2 {
		if spf[p] != 0 {
			continue
		}
		for j := p; j <= limit; j += 2 * p {
			if spf[j] == 0 {
				spf[j] = p
			}
		}
	}
	odd, prev := []int64{1}, []int64{1}
	prevScale := int64(2)
	var total int64
	for n := 3; n <= limit; n++ {
		odd = odd[:1]
		x, scale := n, int64(1)
		for x%2 == 0 {
			x /= 2
			scale *= 2
		}
		for x > 1 {
			p, power, size := spf[x], int64(1), len(odd)
			for x%p == 0 {
				x /= p
				power *= int64(p)
				for _, d := range odd[:size] {
					odd = append(odd, d*power)
				}
			}
		}
		// Reversing each divisor list complements every prime exponent.
		for i, a := range prev {
			b := prev[len(prev)-1-i] * scale * prevScale
			for j, d := range odd {
				value := a * d
				if other := b * odd[len(odd)-1-j]; other > value {
					value = other
				}
				total += value - int64(n)
			}
		}
		prev, odd = odd, prev
		prevScale = scale
	}
	return total
}

func main() {
	fmt.Println(solve(1234567))
}
