package main

import (
	"fmt"
	"math/bits"
)

type fraction struct{ num, den int }

func reduce(num, den int) fraction {
	if den < 0 {
		num, den = -num, -den
	}
	a, b := num, den
	if a < 0 {
		a = -a
	}
	for b != 0 {
		a, b = b, a%b
	}
	return fraction{num / a, den / a}
}

func main() {
	results := make([]map[fraction]bool, 1<<10)
	for d := 0; d < 10; d++ {
		results[1<<d] = map[fraction]bool{{d, 1}: true}
	}

	longest, best := 0, 0
	for mask := 1; mask < 1<<10; mask++ {
		size := bits.OnesCount(uint(mask))
		if size < 2 || size > 4 {
			continue
		}
		values := make(map[fraction]bool)
		results[mask] = values
		// Split at the last operation, including the two-pair grouping.
		for left := (mask - 1) & mask; left != 0; left = (left - 1) & mask {
			right := mask ^ left
			if left > right {
				continue
			}
			for x := range results[left] {
				for y := range results[right] {
					a, b, c, d := x.num, x.den, y.num, y.den
					values[reduce(a*d+b*c, b*d)] = true
					values[reduce(a*c, b*d)] = true
					values[reduce(a*d-b*c, b*d)] = true
					values[reduce(b*c-a*d, b*d)] = true
					if c != 0 {
						values[reduce(a*d, b*c)] = true
					}
					if a != 0 {
						values[reduce(b*c, a*d)] = true
					}
				}
			}
		}
		if size == 4 {
			n := 0
			for values[fraction{n + 1, 1}] {
				n++
			}
			if n > longest {
				longest, best = n, mask
			}
		}
	}
	for d := 0; d < 10; d++ {
		if best&(1<<d) != 0 {
			fmt.Print(d)
		}
	}
	fmt.Println()
}
