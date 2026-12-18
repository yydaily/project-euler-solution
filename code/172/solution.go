package main

import "fmt"

func main() {
	// ways[length] counts strings over the digits processed so far.
	ways := [19]int64{1}
	for digit := 0; digit < 10; digit++ {
		var next [19]int64
		for length := 0; length <= 18; length++ {
			choose := 1
			for copies := 0; copies <= 3 && copies <= length; copies++ {
				next[length] += int64(choose) * ways[length-copies]
				choose = choose * (length - copies) / (copies + 1)
			}
		}
		ways = next
	}
	// By symmetry one tenth of the strings start with zero.
	fmt.Println(ways[18] / 10 * 9)
}
