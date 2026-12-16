package main

import (
	"fmt"
	"math/bits"
)

func displaysSquares(a, b int) bool {
	for i := 1; i <= 9; i++ {
		tens := 1 << (i * i / 10)
		units := 1 << (i * i % 10)
		if (a&tens == 0 || b&units == 0) && (b&tens == 0 || a&units == 0) {
			return false
		}
	}
	return true
}

func main() {
	const reversible = 1<<6 | 1<<9
	var cubes []int
	for mask := 0; mask < 1<<10; mask++ {
		if bits.OnesCount(uint(mask)) != 6 {
			continue
		}
		// Keep one entry per original labeling, even if display masks coincide.
		display := mask
		if mask&reversible != 0 {
			display |= reversible
		}
		cubes = append(cubes, display)
	}
	total := 0
	for i, a := range cubes {
		for _, b := range cubes[i:] {
			if displaysSquares(a, b) {
				total++
			}
		}
	}
	fmt.Println(total)
}
