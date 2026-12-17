package main

import "fmt"

func tilings(length int) int64 {
	// F(-3), F(-2), F(-1), F(0). Only the empty row has one tiling.
	var a, b, c, d int64 = 0, 0, 0, 1
	for n := 1; n <= length; n++ {
		a, b, c, d = b, c, d, a+b+c+d
	}
	return d
}

func main() {
	fmt.Println(tilings(50))
}
