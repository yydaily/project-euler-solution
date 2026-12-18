package main

import "fmt"

func main() {
	const w, h = 9, 12
	states := map[int]int64{0: 1}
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

		next := make(map[int]int64)
		for mask, ways := range states {
			if mask&1 != 0 {
				next[mask>>1] += ways
				continue
			}
			for _, piece := range pieces {
				if mask&piece == 0 {
					next[(mask|piece)>>1] += ways
				}
			}
		}
		states = next
	}
	fmt.Println(states[0])
}
