package main

import (
	"fmt"
	"math/bits"
)

var masks = []int{0, 1, 2, 4, 5}

func strip(limit, step, cross int64) (cost [6]int) {
	if limit == 0 {
		return
	}
	next := strip(limit/step, step, cross)
	full := 1
	if limit >= cross {
		full = 3
	}
	if limit >= cross*cross {
		full = 7
	}
	for a := range cost {
		cost[a] = 100
		for _, b := range masks {
			if b > full || a&(b|2*b) != 0 {
				continue
			}
			gaps := bits.OnesCount(uint(full &^ (a | b | 2*b)))
			if gaps+next[b] < cost[a] {
				cost[a] = gaps + next[b]
			}
		}
	}
	return
}

func boundary(limit int64) int {
	right, top := strip(limit/8, 2, 3), strip(limit/27, 3, 2)
	full, best := 0, 100
	for i := 0; i < 3; i++ {
		v := int64(1) << i
		for j := 0; j < 3; j++ {
			if v <= limit {
				full |= 1 << (3*i + j)
			}
			v *= 3
		}
	}
	for _, a := range masks {
		for _, b := range masks {
			for _, c := range masks {
				marked := a | b<<3 | c<<6
				if a&(b|2*b) != 0 || b&(c|2*c) != 0 || marked&^full != 0 {
					continue
				}
				cover := marked | marked<<3 | (marked&0333)<<1
				row := (a >> 2) | ((b >> 2) << 1) | ((c >> 2) << 2)
				cost := bits.OnesCount(uint(full&^cover)) + right[c] + top[row]
				if cost < best {
					best = cost
				}
			}
		}
	}
	return best
}

func loss(limit int64) int {
	holes := 0
	if limit < 54 {
		if limit >= 6 {
			holes++
		}
		if limit >= 24 {
			holes++
		}
		return holes
	}
	for v := int64(6); v <= limit; v *= 8 {
		holes++
	}
	for v := int64(9); v <= limit; v *= 27 {
		holes++
	}
	return holes
}

func solve(n int64) int64 {
	total := n
	for two := int64(1); two <= n; two *= 2 {
		for v := two; v <= n; v *= 3 {
			if loss(v) == loss(v-1) {
				continue
			}
			if boundary(v) != loss(v) {
				panic("Bounds differ")
			}
			q := n / v
			total -= q - q/2 - q/3 + q/6
		}
	}
	return total
}

func main() {
	fmt.Println(solve(10000000000000000))
}
