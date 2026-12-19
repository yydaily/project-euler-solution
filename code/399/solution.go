package main

import (
	"fmt"
	"math"
	"math/bits"
)

func multiply(a, b, mod uint64) uint64 {
	if mod <= 5000000 {
		return a * b % mod
	}
	hi, lo := bits.Mul64(a, b)
	_, rem := bits.Div64(hi, lo, mod)
	return rem
}

func fib(n int, mod uint64) uint64 {
	a, b := uint64(0), uint64(1)
	for bit := 1 << (bits.Len(uint(n)) - 1); bit != 0; bit >>= 1 {
		c := multiply(a, (2*b+mod-a)%mod, mod)
		d := (multiply(a, a, mod) + multiply(b, b, mod)) % mod
		if n&bit == 0 {
			a, b = c, d
		} else {
			a, b = d, (c+d)%mod
		}
	}
	return a
}

func rank(p int) int {
	if p == 5 {
		return 5
	}
	r := p + 1
	if p%5 == 1 || p%5 == 4 {
		r = p - 1
	}
	rest := r
	for q := 2; q*q <= rest; q++ {
		if rest%q != 0 {
			continue
		}
		for rest%q == 0 {
			rest /= q
		}
		for r%q == 0 && fib(r/q, uint64(p)) == 0 {
			r /= q
		}
	}
	if rest > 1 && fib(r/rest, uint64(p)) == 0 {
		r /= rest
	}
	return r
}

func findIndex(target int) int {
	const limit = 160_000_000
	const capPrime = limit / 32
	composite := make([]bool, capPrime+1)
	excluded := make([]bool, limit+1)
	for p := 2; p <= capPrime; p++ {
		if composite[p] {
			continue
		}
		if p <= capPrime/p {
			for j := p * p; j <= capPrime; j += p {
				composite[j] = true
			}
		}
		step := int64(p) * int64(rank(p))
		for j := step; j <= limit; j += step {
			excluded[j] = true
		}
	}
	for i := 1; i <= limit; i++ {
		if !excluded[i] {
			target--
			if target == 0 {
				return i
			}
		}
	}
	panic("Increase the index bound")
}

func main() {
	n := findIndex(100_000_000)
	root := math.Sqrt(5)
	x := float64(n)*math.Log10((1+root)/2) - math.Log10(root)
	fmt.Printf("%016d,%.1fe%d\n", fib(n, 10_000_000_000_000_000), math.Pow(10, x-math.Floor(x)), int(x))
}
