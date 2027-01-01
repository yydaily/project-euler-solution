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
	composite := make([]bool, limit/2+1)
	var primes []int
	products := []int{1}
	for q := 2; q <= limit; q++ {
		if q > 2 && (q%2 == 0 || composite[q/2]) {
			continue
		}
		if q > 2 && q <= limit/q {
			primes = append(primes, q)
			for i := q * q; i <= limit; i += 2*q {
				composite[i/2] = true
			}
		}
		if q > 2 && (q%4 != 1 || !hits(q, 2)) {
			continue
		}
		n := q - 1
		for n%2 == 0 {
			n /= 2
		}
		for _, p := range primes {
			if p*p > n {
				break
			}
			if n%p != 0 {
				continue
			}
			if !hits(q, p) {
				n = 0
				break
			}
			for n%p == 0 {
				n /= p
			}
		}
		if n == 0 || (n > 1 && !hits(q, n)) {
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
