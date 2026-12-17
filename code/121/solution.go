package main

import "fmt"

func main() {
	const turns = 15
	const maxRed = (turns - 1) / 2
	weights := [maxRed + 1]int64{1}
	denominator := int64(1)
	for t := 1; t <= turns; t++ {
		denominator *= int64(t + 1)
		// Descending order keeps weights[r-1] from the previous turn.
		for r := min(t, maxRed); r > 0; r-- {
			weights[r] += int64(t) * weights[r-1]
		}
	}
	var winning int64
	for _, w := range weights {
		winning += w
	}
	fmt.Println(denominator / winning)
}
