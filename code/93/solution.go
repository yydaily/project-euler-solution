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
		var targets map[int]bool
		if size < 4 {
			results[mask] = make(map[fraction]bool)
		} else {
			targets = make(map[int]bool)
		}
		add := func(num, den int) {
			if size < 4 {
				results[mask][reduce(num, den)] = true
			} else if num%den == 0 && num/den > 0 {
				targets[num/den] = true
			}
		}
		// Split at the last operation, including the two-pair grouping.
		for left := (mask - 1) & mask; left != 0; left = (left - 1) & mask {
			right := mask ^ left
			if left > right {
				continue
			}
			for x := range results[left] {
				for y := range results[right] {
					a, b, c, d := x.num, x.den, y.num, y.den
					add(a*d+b*c, b*d)
					add(a*c, b*d)
					add(a*d-b*c, b*d)
					add(b*c-a*d, b*d)
					if c != 0 {
						add(a*d, b*c)
					}
					if a != 0 {
						add(b*c, a*d)
					}
				}
			}
		}
		if size == 4 {
			n := 0
			for targets[n+1] {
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
