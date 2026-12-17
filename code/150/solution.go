package main

import "fmt"

func main() {
	const rows = 1000
	prefix := make([][]int, rows)
	var t int64
	for r := 0; r < rows; r++ {
		prefix[r] = make([]int, r+2)
		for c := 0; c <= r; c++ {
			t = (615949*t + 797807) % (1 << 20)
			prefix[r][c+1] = prefix[r][c] + int(t) - (1 << 19)
		}
	}
	best := int64(prefix[0][1])
	for top := 0; top < rows; top++ {
		// Extend every triangle with this top row by one row at a time.
		totals := make([]int64, top+1)
		for bottom := top; bottom < rows; bottom++ {
			row := prefix[bottom]
			width := bottom - top + 1
			for c := 0; c <= top; c++ {
				totals[c] += int64(row[c+width] - row[c])
				best = min(best, totals[c])
			}
		}
	}
	fmt.Println(best)
}
