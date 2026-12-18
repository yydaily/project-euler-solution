package main

import "fmt"

const mod int64 = 282475249 // 7^10
const half = (mod + 1) / 2

// Greedy Fibonacci expansion. The last selected index fixes the rounding.
func floorRatio(n int64) int64 {
	a, b := int64(1), int64(1)
	index, last := 2, 0
	var sum int64
	for b <= n {
		a, b = b, a+b
		index++
	}
	for n > 0 {
		a, b = b-a, a
		index--
		if b <= n {
			sum += a
			n -= b
			last = index
		}
	}
	if last%2 == 0 {
		sum--
	}
	return sum
}

func triangle(n int64) int64 { n %= mod; return n * (n + 1) / 2 % mod }
func squares(n int64) int64 {
	n %= mod
	return n * (n + 1) % mod * (2*n + 1) % mod * ((5*mod + 1) / 6) % mod
}
func norm(x int64) int64 { return (x%mod + mod) % mod }

// Sums of a_i, a_i^2 and i*a_i, where a_i = floor(i/phi).
func moments(n int64) (int64, int64, int64) {
	if n == 0 {
		return 0, 0, 0
	}
	m := floorRatio(n)
	a, b, c := moments(m)
	t, q := triangle(m), squares(m)
	n %= mod
	m %= mod
	return norm(n*m - t - a), norm(n*m%mod*m - 2*q + t - 2*c + a), norm(m*triangle(n) - (q+2*c+b+t+a)*half)
}

func solve(n int64) int64 {
	a, b, c := moments(n)
	return norm((n-1)%mod*triangle(n) - c - (a+b)*half)
}

func main() { fmt.Println(solve(10000000000000000)) }
