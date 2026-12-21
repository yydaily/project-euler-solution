package main

import (
	"fmt"
)

func identity(e, m int64) bool {
	x, y, a, b := int64(1), int64(0), int64(1), int64(1)
	for ; e > 0; e /= 2 {
		if e%2 == 1 {
			x, y = (x*a+7*y*b)%m, (x*b+y*a)%m
		}
		a, b = (a*a+7*b*b)%m, 2*a*b%m
	}
	return x == 1 && y == 0
}
func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func solve(n int) int64 {
	factor := make([]int, n+2)
	for i := range factor {
		factor[i] = i
	}
	for p := 2; p*p <= n+1; p++ {
		if factor[p] == p {
			for j := p * p; j <= n+1; j += p {
				factor[j] = p
			}
		}
	}
	order := make([]int64, n+1)
	var total int64
	for x := 5; x <= n; x += 2 {
		if x%3 == 0 {
			continue
		}
		p := factor[x]
		var e int64
		if p == x {
			e = 7
			if p != 7 {
				e = int64(p)*int64(p) - 1
				for _, side := range []int{p - 1, p + 1} {
					for v := side; v > 1; {
						q := factor[v]
						for v%q == 0 {
							v /= q
						}
						d := int64(q)
						for e%d == 0 && identity(e/d, int64(p)) {
							e /= d
						}
					}
				}
			}
		} else {
			t := x
			for t%p == 0 {
				t /= p
			}
			if t == 1 {
				e = order[x/p]
				if !identity(e, int64(x)) {
					e *= int64(p)
				}
			} else {
				a, b := order[t], order[x/t]
				e = a / gcd(a, b) * b
			}
		}
		order[x] = e
		total += e
	}
	return total
}
func main() { fmt.Println(solve(1000000)) }
