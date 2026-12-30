package main

import "fmt"

func main() {
	const w, h = 9, 12
	states := make([]int64, 1<<(2*w))
	states[0] = 1
	active, next := []int{0}, []int{}
	for pos := 0; pos < w*h; pos++ {
		row, col := pos/w, pos%w
		// Bit zero is the current cell. Store the two other squares.
		var pieces []int
		if col+2 < w {
			pieces = append(pieces, 1<<1|1<<2)
		}
		if row+2 < h {
			pieces = append(pieces, 1<<w|1<<(2*w))
		}
		if row+1 < h && col+1 < w {
			pieces = append(pieces, 1<<1|1<<w, 1<<1|1<<(w+1), 1<<w|1<<(w+1))
		}
		if row+1 < h && col > 0 {
			pieces = append(pieces, 1<<(w-1)|1<<w)
		}

		next = next[:0]
		add := func(target int, ways int64) {
			if states[target] == 0 {
				next = append(next, target)
			}
			states[target] += ways
		}
		for _, mask := range active {
			// pos + popcount(mask) is a multiple of 3, so adjacent layers are disjoint.
			ways := states[mask]
			states[mask] = 0
			if mask&1 != 0 {
				add(mask>>1, ways)
				continue
			}
			for _, piece := range pieces {
				if mask&piece == 0 {
					add((mask|piece)>>1, ways)
				}
			}
		}
		active, next = next, active
	}
	fmt.Println(states[0])
}
