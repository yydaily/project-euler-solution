package main

import "fmt"

func main() {
	const maxDigits = 9
	total := 0
	// Even lengths: 20 outer pairs, then 30 choices per inner pair.
	ways := 20
	for length := 2; length <= maxDigits; length += 2 {
		total += ways
		ways *= 30
	}
	// Lengths 4k+3: 5 center digits and alternating carries.
	ways = 20 * 5
	for length := 3; length <= maxDigits; length += 4 {
		total += ways
		ways *= 20 * 25
	}
	fmt.Println(total)
}
