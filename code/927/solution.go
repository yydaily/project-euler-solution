package main

import (
	"fmt"
)

func hits(q, p int) bool {
	x, anchor := int64(1), int64(1)
	m := int64(q)
	for span := 1; ; span *= 2 {
		for i := 0; i < span; i++ {
			if p == 2 {
				x = (x*x + 1) % m
			} else {
				y, base := int64(1), x
				for e := p; e > 0; e /= 2 {
					if e%2 == 1 {
						y = y * base % m
					}
					base = base * base % m
				}
				x = (y + 1) % m
			}
			if x == 0 {
				return true
			}
			if x == anchor {
				return false
			}
		}
		anchor = x
	}
}

func solve(limit int) int64 {
	factor := make([]int32, limit+1)
	products := []int{1}
	for q := 2; q <= limit; q++ {
		if factor[q] != 0 {
			continue
		}
		if q <= limit/q {
			for i := q * q; i <= limit; i += q {
				if factor[i] == 0 {
					factor[i] = int32(q)
				}
			}
		}
		if q > 2 && (q%4 != 1 || !hits(q, 2)) {
			continue
		}
		n := q - 1
		for n%2 == 0 {
			n /= 2
		}
		for n > 1 {
			p := int(factor[n])
			if p == 0 {
				p = n
			}
			if !hits(q, p) {
				break
			}
			for n%p == 0 {
				n /= p
			}
		}
		if n != 1 {
			continue
		}
		if q <= limit/q && hits(q*q, 2) {
			panic("square needs testing")
		}
		for _, x := range products {
			if x <= limit/q {
				products = append(products, x*q)
			}
		}
	}
	var total int64
	for _, x := range products {
		total += int64(x)
	}
	return total
}

func main() {
	fmt.Println(solve(10000000))
}
