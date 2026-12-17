package main

import "fmt"

func main() {
	const size = 2000
	var history [55]int
	var column [size]int
	var diagonal, anti [2*size - 1]int
	best := -500_000
	for r := 0; r < size; r++ {
		horizontal := 0
		for c := 0; c < size; c++ {
			k := r*size + c + 1
			slot := (k - 1) % 55
			var value int
			if k <= 55 {
				i := int64(k)
				value = int((100003-200003*i+300007*i*i*i)%1_000_000) - 500_000
			} else {
				// The slot holds s[k-55], 31 slots ahead is s[k-24].
				value = (history[slot]+history[(slot+31)%55]+1_000_000)%1_000_000 - 500_000
			}
			history[slot] = value

			d, a := c-r+size-1, c+r
			horizontal = max(0, horizontal) + value
			column[c] = max(0, column[c]) + value
			diagonal[d] = max(0, diagonal[d]) + value
			anti[a] = max(0, anti[a]) + value
			best = max(best, horizontal, column[c], diagonal[d], anti[a])
		}
	}
	fmt.Println(best)
}
