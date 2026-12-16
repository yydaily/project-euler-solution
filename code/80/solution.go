package main

import (
	"fmt"
	"math/big"
)

func main() {
	// Each non-square in 1..100 has exactly one integer digit.
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(2*99), nil)
	total := 0
	next := 1
	for n := 1; n <= 100; n++ {
		if n == next*next {
			next++
			continue
		}
		scaled := new(big.Int).Mul(big.NewInt(int64(n)), scale)
		for _, digit := range scaled.Sqrt(scaled).String() {
			total += int(digit - '0')
		}
	}
	fmt.Println(total)
}
