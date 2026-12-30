package main

import (
	"fmt"
	"math/bits"
)

const n = 1000

type row [n/64 + 2]uint64 // One zero word for windows crossing the end.

func (r *row) set(i int) {
	r[i/64] |= 1 << (i % 64)
}

func (r *row) window(start int) uint64 {
	i, shift := start/64, start%64
	return r[i]>>shift | r[i+1]<<(64-shift)
}

func main() {
	var pairs, fixed, byGap, triples [n + 1]row
	mark := func(a, b, c int) {
		pairs[a].set(b)
		fixed[c].set(b - a)
		byGap[b-a].set(c)
	}

	total := 0
	for x := 0; x <= n; x++ {
		for y := x; y <= n; y++ {
			if pairs[x].window(y)&1 != 0 {
				continue
			}
			gap := y - x
			for start := y; start <= n; start += 64 {
				// Bit i represents the candidate z = start + i.
				blocked := pairs[x].window(start) | pairs[y].window(start) |
					fixed[x].window(start-y) | fixed[y].window(start-x) |
					byGap[gap].window(start) | triples[gap].window(start-x)
				if ^blocked == 0 {
					continue
				}
				z := start + bits.TrailingZeros64(^blocked)
				if z > n {
					break
				}
				total += x + y + z
				mark(x, y, z)
				mark(x, z, y)
				mark(y, z, x)
				triples[gap].set(z - x)
				break // Larger z can move to this losing position.
			}
		}
	}
	fmt.Println(total)
}
