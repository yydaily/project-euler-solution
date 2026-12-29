package main

import (
	"fmt"
	"math"
)

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func squarefreePart(n int64) int64 {
	for d := int64(2); d*d <= n; d++ {
		for n%(d*d) == 0 {
			n /= d * d
		}
	}
	return n
}

func main() {
	const limit = 1_000_000_000_000
	squares := make(map[int64]bool)
	for b := int64(1); ; b++ {
		minCube := (b + 1) * (b + 1) * (b + 1)
		if minCube*b+b*b >= limit {
			break
		}
		required := squarefreePart(b)
		for s := int64(1); s <= b; s++ {
			// The squarefree part of c must divide b, and vice versa.
			if b%s != 0 || squarefreePart(s) != s {
				continue
			}
			for t := int64(1); ; t++ {
				c := s * t * t
				leading, offset := b*c*c, b*b*c
				if minCube*leading+offset >= limit {
					break
				}
				if c%required != 0 {
					continue
				}
				for a := b + 1; ; a++ {
					n := a*a*a*leading + offset
					if n >= limit {
						break
					}
					root := int64(math.Sqrt(float64(n)))
					if root*root == n && gcd(a, b) == 1 {
						squares[n] = true
					}
				}
			}
		}
	}
	var total int64
	for n := range squares {
		total += n
	}
	fmt.Println(total)
}
