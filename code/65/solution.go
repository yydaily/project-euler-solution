package main

import (
	"fmt"
	"math/big"
)

func main() {
	// Numerators before and at the first convergent, [2].
	previous, current := big.NewInt(1), big.NewInt(2)
	var product big.Int
	for i := 2; i <= 100; i++ {
		a := 1
		if i%3 == 0 {
			a = 2 * (i / 3)
		}
		product.SetInt64(int64(a))
		product.Mul(&product, current)
		previous.Add(previous, &product)
		previous, current = current, previous
	}

	sum := 0
	for _, digit := range current.String() {
		sum += int(digit - '0')
	}
	fmt.Println(sum)
}
