package main

import (
	"fmt"
	"math/big"
)

func power(a, b int64) *big.Int {
	return new(big.Int).Exp(big.NewInt(a), big.NewInt(b), nil)
}

func main() {
	target := new(big.Int).Mul(power(2000, 1000), power(10, 9))
	low, high := int64(333), int64(1000)
	for high-low > 1 {
		w := (low + high) / 2
		losses := 1000 - w
		value := new(big.Int).Mul(power(6*w, w), power(3*losses, losses))
		if value.Cmp(target) >= 0 {
			high = w
		} else {
			low = w
		}
	}
	favorable, choose := big.NewInt(0), big.NewInt(1)
	for w := int64(1000); w >= high; w-- {
		favorable.Add(favorable, choose)
		choose.Mul(choose, big.NewInt(w)).Quo(choose, big.NewInt(1001-w))
	}
	scaled := new(big.Int).Mul(favorable, power(10, 12))
	scaled.Add(scaled, power(2, 999)).Rsh(scaled, 1000)
	fmt.Printf("0.%012d\n", scaled)
}
