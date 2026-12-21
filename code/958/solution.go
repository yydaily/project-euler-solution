package main

import (
	"fmt"
)

var fib [80]int

// x >= y and u*x + v*y = 1. Return n if this prefix cannot work.
func search(n, x, y, u, v, k int) int {
	if x*fib[k+1]+y*fib[k] < n || x+k*y > n {
		return n
	}
	if x >= fib[k+1] {
		b := ((n%x)*v%x + x) % x
		if b == 0 {
			b = x
		}
		if b > fib[k+1] {
			return n
		}
		a := (n - b*y) / x
		if a < 1 || a > fib[k+1] {
			return n
		}
		for k > 1 && a != b {
			if a > b {
				a, b = b, a-b
				x, y = x+y, x
			} else {
				b -= a
				x += y
			}
			k--
		}
		if k == 1 && a == 1 && b == 1 {
			return y
		}
		return n
	}
	best := search(n, x+y, x, v, u-v, k-1)
	if x == y {
		return best
	}
	other := search(n, x+y, y, u, v-u, k-1)
	if best < other {
		return best
	}
	return other
}

func solve(n int) int {
	fib[1] = 1
	for i := 2; i < len(fib); i++ {
		fib[i] = fib[i-1] + fib[i-2]
	}
	for k := 1; k < len(fib)-1; k++ {
		m := search(n, 1, 1, 0, 1, k)
		if m < n {
			return m
		}
	}
	return -1
}

func main() {
	fmt.Println(solve(1000000000039))
}
