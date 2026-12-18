package main

import "fmt"

func main() {
	// For thickness a and hole side h, the tile count is 4*a*(a+h).
	const bound = 1000000 / 4
	total := 0
	for a := 1; a*(a+1) <= bound; a++ {
		total += bound/a - a
	}
	fmt.Println(total)
}
