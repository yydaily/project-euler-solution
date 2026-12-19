package main

import (
	"fmt"
)

const mod int64 = 1004535809

func power(x, e int64) int64 {
	value := int64(1)
	for ; e > 0; e >>= 1 {
		if e&1 != 0 {
			value = value * x % mod
		}
		x = x * x % mod
	}
	return value
}
func transform(a []int64, inverse bool) {
	n := len(a)
	for i, j := 1, 0; i < n; i++ {
		bit := n >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		j ^= bit
		if i < j {
			a[i], a[j] = a[j], a[i]
		}
	}
	for size := 2; size <= n; size *= 2 {
		root := power(3, (mod-1)/int64(size))
		if inverse {
			root = power(root, mod-2)
		}
		half := size / 2
		for i := 0; i < n; i += size {
			w := int64(1)
			for t := i; t < i+half; t++ {
				x, y := a[t], a[t+half]*w%mod
				a[t], a[t+half] = (x+y)%mod, (x+mod-y)%mod
				w = w * root % mod
			}
		}
	}
	if inverse {
		inv := power(int64(n), mod-2)
		for i := range a {
			a[i] = a[i] * inv % mod
		}
	}
}
func solve(n, k int) int64 {
	size := 1
	for size <= 2*n {
		size *= 2
	}
	base, a := make([]int64, size), make([]int64, size)
	composite := make([]bool, 300000)
	last, count := 1, 0
	for p := 2; p < len(composite) && count <= n; p++ {
		if composite[p] {
			continue
		}
		base[count] = int64(p - last)
		last, count = p, count+1
		if p <= len(composite)/p {
			for j := p * p; j < len(composite); j += p {
				composite[j] = true
			}
		}
	}
	if count <= n {
		panic("sieve too short")
	}
	transform(base, false)
	a[0] = 1
	// Square, then optionally multiply by the original polynomial.
	bit := 1
	for bit <= k/2 {
		bit *= 2
	}
	for ; bit > 0; bit >>= 1 {
		transform(a, false)
		for i, x := range a {
			a[i] = x * x % mod
		}
		transform(a, true)
		clear(a[n+1:])
		if k&bit != 0 {
			transform(a, false)
			for i, x := range a {
				a[i] = x * base[i] % mod
			}
			transform(a, true)
			clear(a[n+1:])
		}
	}
	return a[n]
}
func main() { fmt.Println(solve(20000, 20000)) }
