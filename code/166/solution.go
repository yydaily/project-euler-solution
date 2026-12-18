package main

import "fmt"

func grids(s int) int {
	// Three columns suffice. The final two fields are the diagonals.
	var outer, inner []int
	for a := 0; a <= 9; a++ {
		for b := 0; b <= 9; b++ {
			for c := 0; c <= 9; c++ {
				d := s - a - b - c
				if d < 0 || d > 9 {
					continue
				}
				columns := (a << 24) | (b << 18) | (c << 12)
				outer = append(outer, columns|(a<<6)|d)
				inner = append(inner, columns|(b<<6)|c)
			}
		}
	}
	counts := make(map[int]int)
	for _, x := range outer {
		for _, y := range inner {
			counts[x+y]++
		}
	}
	target, total := 0, 0
	for i := 0; i < 5; i++ {
		target = target*64 + s
	}
	for key, ways := range counts {
		// Reflect the lower half vertically, swapping diagonal contributions.
		flipped := (key &^ 4095) | ((key & 63) << 6) | ((key >> 6) & 63)
		total += ways * counts[target-flipped]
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
