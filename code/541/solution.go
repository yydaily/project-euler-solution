package main

import (
	"fmt"
	"math/bits"
)

func inverse(a, m int64) int64 {
	b, x, y := m, int64(1), int64(0)
	for b != 0 {
		x, y = y, x-a/b*y
		a, b = b, a%b
	}
	return (x + m) % m
}
func mul(a, b, m int64) int64 {
	hi, lo := bits.Mul64(uint64(a), uint64(b))
	_, r := bits.Div64(hi, lo, uint64(m))
	return int64(r)
}

type node struct{ n, h int64 }

func solve() int64 {
	const p, digits = 137, 8
	mod := int64(1)
	for i := 0; i < digits; i++ {
		mod *= p
	}
	var v, delta [digits + 1]int64
	for i := 0; i < digits; i++ {
		v[i+1] = v[i]
		for j := 1; j < p; j++ {
			v[i+1] = (v[i+1] + inverse(int64(i*p+j), mod)) % mod
		}
	}
	for i := 0; i <= digits; i++ {
		delta[i] = v[0]
		for j := 0; j < digits-i; j++ {
			v[j] = (v[j+1] + mod - v[j]) % mod
		}
	}
	nodes := []node{{0, 0}}
	for mod > 1 {
		var children []node
		var last int64
		for _, u := range nodes {
			n, s := u.n, u.h/p
			choose := int64(1)
			// All i up to digits are invertible modulo powers of 137.
			for i := int64(1); i <= digits && i <= n; i++ {
				choose = mul(mul(choose, n-i+1, mod), inverse(i, mod), mod)
				s = (s + mul(choose, delta[i], mod)) % mod
			}
			for j := int64(0); j < p; j++ {
				last = n*p + j
				if j > 0 {
					s = (s + inverse(last, mod)) % mod
				}
				if last > 0 && s%p == 0 {
					children = append(children, node{last, s})
				}
			}
		}
		if len(children) == 0 {
			return last
		}
		nodes = children
		mod /= p
	}
	panic("insufficient precision")
}
func main() { fmt.Println(solve()) }
