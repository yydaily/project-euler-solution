package main

import "fmt"

func digitAt(position int) int {
	offset := position - 1
	first, width := 1, 1

	// Each block contains 9 * first integers of the same width.
	for offset >= 9*first*width {
		offset -= 9 * first * width
		first *= 10
		width++
	}

	// The quotient selects the integer, the remainder its digit from the left.
	number := first + offset/width
	trailing := width - 1 - offset%width
	for i := 0; i < trailing; i++ {
		number /= 10
	}
	return number % 10
}

func main() {
	product := 1
	for position := 1; position <= 1_000_000; position *= 10 {
		product *= digitAt(position)
	}
	fmt.Println(product)
}
