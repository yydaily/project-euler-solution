package main

import (
	"fmt"
	"slices"
)

func main() {
	digits := []byte("0123456789")
	offset := 1_000_000 - 1

	factorial := make([]int, len(digits))
	factorial[0] = 1
	for i := 1; i < len(digits); i++ {
		factorial[i] = factorial[i-1] * i
	}

	// With n digits left, each choice of the next digit starts a block of (n - 1)! permutations.
	for len(digits) > 0 {
		blockSize := factorial[len(digits)-1]
		index := offset / blockSize
		offset %= blockSize
		fmt.Printf("%c", digits[index])
		digits = slices.Delete(digits, index, index+1)
	}
	fmt.Println()
}
