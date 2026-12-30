package main

import (
	"fmt"
	"math"
	"math/big"
)

func fits(x, y, gap int64) bool {
	for a := x % 2; a*a <= gap; a += 2 {
		b := a * x / y
		b -= (b + y) % 2
		for t := b; t <= b+2; t += 2 {
			dot := a*x - t*y
			if dot < 0 {
				dot = -dot
			}
			if a*a+t*t+2*dot <= gap {
				return true
			}
		}
	}
	return false
}
func inverse(x, y int64) int64 {
	mod, a, b := y, int64(1), int64(0)
	for y != 0 {
		a, b = b, a-x/y*b
		x, y = y, x%y
	}
	if x != 1 {
		return -1
	}
	return (a + mod) % mod
}
func isqrt(x int64) int64 {
	y := int64(math.Sqrt(float64(x)))
	if y*y > x {
		return y - 1
	}
	if (y+1)*(y+1) <= x {
		return y + 1
	}
	return y
}
func solve(r int64) int64 {
	cap := 4 * r * r
	best, projection := cap-min(10000, 4*r-2), cap
	var side1, side2 int64
	gap, maxX := cap-best, isqrt(cap/2)
	// For a possible doubled midpoint (a,-b), bound t = b*x+a*y first.
	for a := int64(0); a*a <= gap; a++ {
		for b := int64(0); a*a+b*b <= gap; b++ {
			h := a*a + b*b
			if h == 0 {
				continue
			}
			limit := (gap - h) / 2
			lower := h*(cap-gap) - limit*limit
			upper := isqrt(h * (cap - h))
			if upper*upper < lower {
				continue
			}
			lo := max(1, (b*isqrt(lower)-a*limit)/h)
			hi := min(maxX, (b*upper+a*limit)/h)
			for x := lo; x <= hi; x++ {
				for y := isqrt(cap - x*x); y >= x; y-- {
					length := x*x + y*y
					if length < best {
						break
					}
					v := inverse(x, y)
					if v < 0 || !fits(x, y, cap-length) {
						continue
					}
					u := (x*v - 1) / y
					dot := x*u + y*v
					near := min(dot, length-dot)
					if length > best || near < projection {
						best, projection = length, near
						side1, side2 = u*u+v*v, (x-u)*(x-u)+(y-v)*(y-v)
					}
				}
			}
		}
	}
	if side1 == 0 {
		panic("widen search band")
	}
	z := big.NewInt(best)
	z.Mul(z, big.NewInt(side1)).Mul(z, big.NewInt(side2))
	z.Sqrt(z).Add(z, big.NewInt(r)).Quo(z, big.NewInt(2*r))
	return z.Int64()
}
func main() { fmt.Println(solve(10000000)) }
