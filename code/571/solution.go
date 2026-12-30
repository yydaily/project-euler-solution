package main

import (
	"fmt"
	"math/bits"
)

func mask(x int64, base int) int {
	var seen int
	for x > 0 {
		seen |= 1 << (x % int64(base))
		x /= int64(base)
	}
	return seen
}

func solve(n, count int) int64 {
	b := n - 1
	size := int64(b * b * b * b)
	table := make([]int, size)
	for i := range table {
		table[i] = mask(int64(i), b)
	}
	var total int64
	var search func(int64, int)
	search = func(x int64, unused int) {
		if unused != 0 {
			left := bits.OnesCount(uint(unused))
			if n%2 == 0 && 3 <= left && left <= 5 {
				// The low base-(n-1) digits include a forced zero.
				width, unit := int64(1), int64(1)
				for i := 0; i < left; i++ {
					width *= int64(n)
					unit *= int64(b)
				}
				hi := ((x+1)*width - 1) / unit
				possible := false
				for h := x * width / unit; h <= hi; h++ {
					missing := (1 << b) - 2
					for q := h; q > 0; q /= size {
						missing &^= table[q%size]
					}
					if bits.OnesCount(uint(missing)) < left {
						possible = true
						break
					}
				}
				if !possible {
					return
				}
			}
			for choices := unused; choices != 0 && count > 0; choices &= choices - 1 {
				digit := bits.TrailingZeros(uint(choices))
				search(x*int64(n)+int64(digit), unused^(1<<digit))
			}
			return
		}
		seen := 1
		if n%2 == 0 {
			for q := x / int64(b); q > 0; q /= size {
				seen |= table[q%size]
			}
		} else {
			seen = mask(x, b)
		}
		if seen != (1<<b)-1 {
			return
		}
		for base := n - 2; base >= 2; base-- {
			if mask(x, base) != (1<<base)-1 {
				return
			}
		}
		count--
		total += x
	}
	for first := 1; first < n; first++ {
		search(int64(first), ((1<<n)-1)^(1<<first))
	}
	if count != 0 {
		panic("need longer numbers")
	}
	return total
}
func main() { fmt.Println(solve(12, 10)) }
