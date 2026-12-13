package main

import (
	"fmt"
	"math/big"
)

func main() {
	power := new(big.Int).Exp(big.NewInt(2), big.NewInt(1000), nil)
	sum := 0
	for _, digit := range power.String() {
		sum += int(digit - '0')
	}
	fmt.Println(sum)
}
