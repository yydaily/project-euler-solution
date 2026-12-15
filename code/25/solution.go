package main

import (
	"fmt"
	"math"
)

func main() {
	const digits = 1000
	sqrt5 := math.Sqrt(5)
	phi := (1 + sqrt5) / 2

	// F(n) is the nearest integer to phi^n / sqrt(5). The smallest 1000-digit number is 10^999.
	index := (digits - 1 + math.Log10(sqrt5)) / math.Log10(phi)
	fmt.Println(int(math.Ceil(index)))
}
