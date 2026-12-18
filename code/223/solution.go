package main

import (
	"fmt"
	"math"
)

const limit = 25_000_000

func count(w, x, y int64) int64 {
	// Sides are w+x, w+y, w+x+y, with 0 <= x <= y.
	var total int64
	for {
		p := 3*w + 2*(x+y)
		if p > limit {
			return total
		}
		total++
		if p+4*w+10*x > limit {
			return total
		}
		if p+4*w+10*y > limit {
			// Only the first branch can fit. Solve 4*x*k^2 + b*k <= remaining.
			remaining, b := limit-p, 4*w+6*x
			if x == 0 {
				return total + remaining/b
			}
			d := b*b + 16*x*remaining
			s := int64(math.Sqrt(float64(d)))
			for s*s > d {
				s--
			}
			for (s+1)*(s+1) <= d {
				s++
			}
			return total + (s-b)/(8*x)
		}
		if x != y {
			total += count(w+2*y, y, x+2*(w+y))
		}
		if 6*p-w <= limit {
			total += count(p, p-w-y, p-w-x)
		}
		// Avoid recursion along the potentially long first branch.
		w, y = w+2*x, y+2*(w+x)
	}
}

func main() {
	fmt.Println(count(1, 0, 0) + count(1, 0, 1))
}
