package main

import (
	"fmt"
	"math/big"
)

func main() {
	numerator := big.NewInt(1)
	var total int64
	for m := int64(1); m <= 15; m++ {
		// At the maximum x_i = 2*i/(m+1). Reuse the numerator for the next m.
		factor := new(big.Int).Exp(big.NewInt(2*m), big.NewInt(m), nil)
		numerator.Mul(numerator, factor)
		if m == 1 {
			continue
		}
		power := m * (m + 1) / 2
		denominator := new(big.Int).Exp(big.NewInt(m+1), big.NewInt(power), nil)
		total += new(big.Int).Quo(numerator, denominator).Int64()
	}
	fmt.Println(total)
}
