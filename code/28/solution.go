package main

import "fmt"

func main() {
	const side int64 = 1001
	const layers = (side - 1) / 2

	// The four corners of layer k sum to 4(2k + 1)^2 - 12k = 16k^2 + 4k + 4.
	sumK := layers * (layers + 1) / 2
	sumSquares := layers * (layers + 1) * (2*layers + 1) / 6
	fmt.Println(1 + 16*sumSquares + 4*sumK + 4*layers)
}
