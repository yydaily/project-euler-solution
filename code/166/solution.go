package main

import "fmt"

func grids(s int) int {
	if s > 18 {
		return grids(36 - s)
	}
	const base, stride = 19, 19 * 19
	// Three columns suffice. The final two fields are the diagonals.
	var outer, inner []int
	for a := 0; a <= 9; a++ {
		for b := 0; b <= 9; b++ {
			for c := 0; c <= 9; c++ {
				d := s - a - b - c
				if d < 0 || d > 9 {
					continue
				}
				columns := ((a*base+b)*base + c) * stride
				outer = append(outer, columns+a*base+d)
				inner = append(inner, columns+b*base+c)
			}
		}
	}
	// Fixing the five sums and the top-left cell determines both rows.
	counts := make([]byte, stride*stride*base)
	for _, x := range outer {
		for _, y := range inner {
			counts[x+y]++
		}
	}
	target, total := 0, 0
	for i := 0; i < 5; i++ {
		target = target*base + s
	}
	// Only query fields in [0, s] so subtraction cannot borrow.
	for x := 0; x <= s; x++ {
		for y := 0; y <= s; y++ {
			for z := 0; z <= s; z++ {
				col := ((x*base+y)*base + z) * stride
				for p := 0; p <= s; p++ {
					for q := 0; q <= s; q++ {
						total += int(counts[col+p*base+q]) * int(counts[target-col-q*base-p])
					}
				}
			}
		}
	}
	return total
}

func main() {
	total := grids(18)
	for s := 0; s < 18; s++ {
		total += 2 * grids(s)
	}
	fmt.Println(total)
}
