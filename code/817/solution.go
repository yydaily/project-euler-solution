package main

import (
	"fmt"
)

const p int64 = 1000000007

func power(a, e int64) int64 {
	v := int64(1)
	for e > 0 {
		if e%2 == 1 {
			v = v * a % p
		}
		a = a * a % p
		e /= 2
	}
	return v
}

// Compute floor(m*m/p) without forming m*m.
func quotient(m int64) int64 {
	q, r := m/p, m%p
	return q*(m+r) + r*r/p
}

func first(target int64) int64 {
	lo, hi := int64(0), 16*p
	for lo < hi {
		mid := (lo + hi) / 2
		if quotient(mid) < target {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

func solve(limit int64) int64 {
	pending := make([]bool, limit+1)
	var total int64
	left := 0
	for d := int64(1); d <= limit; d++ {
		r := power(p-d, (p+1)/4)
		if r*r%p == p-d {
			if p-r < r {
				r = p - r
			}
			total += r
		} else {
			pending[d] = true
			left++
		}
	}
	for k := int64(1); k <= 256 && left > 0; k++ {
		end := first(k * p)
		for m := first(k*p - limit); m < end; m++ {
			d := k*p - quotient(m)
			if pending[d] {
				pending[d] = false
				left--
				total += m
			}
		}
	}
	if left != 0 {
		panic("Search bound exhausted")
	}
	return total
}

func main() {
	fmt.Println(solve(100000))
}
