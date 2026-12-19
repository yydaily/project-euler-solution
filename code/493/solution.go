package main

import "fmt"

func main() {
	// For a fixed colour, condition each draw on missing it so far.
	absent := 1.0
	for i := 0; i < 20; i++ {
		absent *= float64(60-i) / float64(70-i)
	}
	fmt.Printf("%.9f\n", 7*(1-absent))
}
