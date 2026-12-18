package main

import "fmt"

func main() {
	var counts [10][10]int64
	for first := 1; first <= 9; first++ {
		counts[0][first] = 1
	}
	for length := 2; length <= 20; length++ {
		var next [10][10]int64
		for b := 0; b <= 9; b++ {
			var prefix int64
			for a := 0; a+b <= 9; a++ {
				// All previous digits up to a are valid for c = 9 - b - a.
				prefix += counts[a][b]
				next[b][9-b-a] = prefix
			}
		}
		counts = next
	}
	var total int64
	for _, row := range counts {
		for _, v := range row {
			total += v
		}
	}
	fmt.Println(total)
}
