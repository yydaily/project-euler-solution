package main

import (
	"fmt"
)

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func power(b, k int64) int64 {
	p := int64(1)
	for ; k > 0; k-- {
		p *= b
	}
	return p
}
func digits(x, base int64) int {
	bits := 0
	for x != 0 {
		bits |= 1 << (x % base)
		x /= base
	}
	return bits
}
func scan(base, ua, ub, uc int64) int64 {
	var total int64
	for m := int64(2); m*m < uc && m < ua; m++ {
		reach := min(m/2, (ua-1)/m)
		for edge := int64(1); edge <= reach; edge++ {
			for side := 0; side < 2; side++ {
				v := edge
				if side == 1 {
					if edge*2 == m {
						break
					}
					v = m - edge
				}
				if (m-v)%3 == 0 {
					continue
				}
				x, y, c := m*m-v*v, 2*m*v+v*v, m*m+m*v+v*v
				a, b := min(x, y), max(x, y)
				hi := min((ua-1)/a, (ub-1)/b, (uc-1)/c)
				if hi == 0 {
					continue
				}
				lo := 1 + max((ua/base-1)/a, (ub/base-1)/b, (uc/base-1)/c)
				if lo > hi || gcd(m, v) != 1 {
					continue
				}
				for t := lo; t <= hi; t++ {
					if (t*(a+b+c)-base*(base-1)/2)%(base-1) != 0 {
						continue
					}
					mask := digits(t*a, base) | digits(t*b, base) | digits(t*c, base)
					if mask == (1<<base)-1 {
						total += t * c
					}
				}
			}
		}
	}
	return total
}
func solve() int64 {
	var total int64
	for b := int64(9); b <= 18; b++ {
		for k := (b + 2) / 3; k <= (b+2)/2; k++ {
			for j := k - 1; j <= k; j++ {
				i := b - j - k
				if i >= 1 && i <= j {
					total += scan(b, power(b, i), power(b, j), power(b, k))
				}
			}
		}
	}
	return total
}
func main() { fmt.Println(solve()) }
