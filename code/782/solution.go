package main

import (
	"fmt"
	"math/bits"
)

func solve(n int) int {
	size := n * n
	marks := make([]byte, size/16+1)
	mark := func(k int) {
		i := min(k, size-k)
		marks[i>>3] |= 1 << (i & 7)
	}
	for a := 1; a <= n; a++ {
		for b := a; b <= n; b++ {
			mark(a * b)
		}
		for b := 1; b < n-a; b++ {
			c, ab := n-a-b, 2*a*b
			mark(a*a + c*c + ab)
			if b > c {
				mark(a*a + ab)
			}
			if a <= b {
				mark(a*a + b*b)
				mark(c*c + ab)
				if b <= c {
					mark(a*a + b*b + c*c)
					mark(a*b + b*c + c*a)
				}
			}
		}
	}

	// Subtract one for each threshold (3, 2, 1) met by a given k.
	total := 4 * (size + 1)
	for threshold := 3; threshold >= 2; threshold-- {
		if threshold == 2 {
			clear(marks)
			mark(0)
			for a := 1; a < n; a++ {
				mark(a * a)
				mark(2 * a * (n - a))
			}
		}
		for _, x := range marks {
			total -= 2 * bits.OnesCount8(x)
		}
		if size%2 == 0 {
			total += int(marks[len(marks)-1] >> ((size / 2) & 7) & 1)
		}
	}
	return total - 2
}
func main() { fmt.Println(solve(10000)) }
