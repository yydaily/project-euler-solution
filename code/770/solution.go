package main

import (
	"fmt"
)

func threshold(a, b int64) int64 {
	// a/b = X/(2-X). Enclose pi between consecutive billionths.
	scaled := a * a * 1000000000
	low, high := b*b*3141592653, b*b*3141592654
	n := (4*scaled + 3*low - 1) / (4 * low)
	if (3*n-2)*high >= 3*scaled {
		panic("Bounds do not certify the previous integer")
	}
	return n
}
func main() { fmt.Println(threshold(19999, 1)) }
