package main

import (
	"fmt"
)

func inverse(a, m int64) int64 {
	x, y, b := int64(1), int64(0), m
	for b != 0 {
		q := a / b
		a, b = b, a%b
		x, y = y, x-q*y
	}
	return (x%m + m) % m
}
func solve(n int64) int64 {
	limit := (n - 1) / 2
	factor := make([]int64, limit+1)
	for i := range factor {
		factor[i] = int64(i)
	}
	for p := int64(2); p*p <= limit; p++ {
		if factor[p] == p {
			for j := p * p; j <= limit; j += p {
				factor[j] = p
			}
		}
	}
	var total int64
	var roots [256]int64
	for d := int64(1); d <= limit; d++ {
		roots[0] = 0
		if d == 1 {
			roots[0] = 1
		}
		length, base, left := 1, int64(1), d
		for left > 1 {
			p, power := factor[left], int64(1)
			for left%p == 0 {
				power *= p
				left /= p
			}
			ways := 2
			if power == 2 {
				ways = 1
			} else if p == 2 && power > 4 {
				ways = 4
			}
			inv := inverse(base, power)
			for i := 0; i < length; i++ {
				x := roots[i]
				for j := 0; j < ways; j++ {
					target := int64(1-2*(j%2)) + int64(j/2)*(power/2)
					shift := ((target-x)*inv%power + power) % power
					roots[i+j*length] = x + base*shift
				}
			}
			length *= ways
			base *= power
		}
		for _, root := range roots[:length] {
			first := 2*d + root
			if first > n {
				continue
			}
			c := (n-first)/d + 1
			tri := c * (c - 1) / 2
			total += c*((first*first-1)/d) + 2*first*tri + d*tri*(2*c-1)/3
		}
	}
	return total
}
func main() { fmt.Println(solve(2000000)) }
