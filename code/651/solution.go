package main

import (
	"fmt"
)

const mod = 1000000007

func power(a, e int64) int64 {
	result := int64(1)
	for ; e > 0; e /= 2 {
		if e%2 == 1 {
			result = result * a % mod
		}
		a = a * a % mod
	}
	return result
}
func phi(x int64) int64 {
	result := x
	for p := int64(2); p*p <= x; p++ {
		if x%p != 0 {
			continue
		}
		result -= result / p
		for x%p == 0 {
			x /= p
		}
	}
	if x > 1 {
		result -= result / x
	}
	return result
}
func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

type cycleType struct{ weight, length, cycles, fixed int64 }

func types(n int64) []cycleType {
	var out []cycleType
	for d := int64(1); d*d <= n; d++ {
		if n%d != 0 {
			continue
		}
		out = append(out, cycleType{phi(d), d, n / d, 0})
		if d*d != n {
			out = append(out, cycleType{phi(n / d), n / d, d, 0})
		}
	}
	if n%2 == 1 {
		out = append(out, cycleType{n, 2, n / 2, 1})
	} else {
		out = append(out, cycleType{n / 2, 2, n/2 - 1, 2}, cycleType{n / 2, 2, n / 2, 0})
	}
	return out
}
func patterns(m, a, b int64) int64 {
	right := types(b)
	var total int64
	for _, x := range types(a) {
		for _, y := range right {
			cycles := x.cycles*y.cycles*gcd(x.length, y.length) + x.fixed*(y.cycles+y.fixed) + y.fixed*x.cycles
			onto, choose := int64(0), int64(1)
			for j := int64(1); j <= m; j++ {
				choose = choose * (m - j + 1) / j
				term := choose % mod * power(j, cycles) % mod
				if (m-j)%2 == 0 {
					onto += term
				} else {
					onto -= term
				}
			}
			total = (total + x.weight*y.weight%mod*(onto%mod)) % mod
		}
	}
	return (total + mod) * power(4*a*b%mod, mod-2) % mod
}
func solve() int64 {
	a, b := int64(2), int64(3)
	var total int64
	for i := int64(4); i <= 40; i++ {
		total += patterns(i, a, b)
		a, b = b, a+b
	}
	return total % mod
}
func main() { fmt.Println(solve()) }
