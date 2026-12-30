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
func uniqueDigits(a, b, c, base int64) bool {
	bits := 0
	for _, x := range [3]int64{a, b, c} {
		for x != 0 {
			bit := 1 << (x % base)
			if bits&bit != 0 {
				return false
			}
			bits |= bit
			x /= base
		}
	}
	return true
}
func scan(base, ua, ub, uc int64) int64 {
	q := base - 1
	steps := make([]int64, q)
	for r := range steps {
		steps[r] = q / gcd(int64(r), q)
	}
	var total int64
	for m := int64(2); m*m < uc && m < ua; m++ {
		for edge := int64(1); edge <= m/2; edge++ {
			if edge*(2*m-edge) >= ua {
				break
			}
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
				if a >= ua || b >= ub || c >= uc {
					continue
				}
				hi := min((ua-1)/a, (ub-1)/b, (uc-1)/c)
				lo := 1 + max((ua/base-1)/a, (ub/base-1)/b, (uc/base-1)/c)
				if lo > hi {
					continue
				}
				step := steps[(a+b+c)%q]
				offset := int64(0)
				if base%2 == 1 {
					if step%2 == 1 {
						continue
					}
					offset = step / 2
				}
				lo += (offset + step - lo%step) % step
				if lo > hi || gcd(m, v) != 1 {
					continue
				}
				for t := lo; t <= hi; t += step {
					if uniqueDigits(t*a, t*b, t*c, base) {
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
