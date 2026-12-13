package main

import (
	"fmt"
	"math/big"
)

func main() {
	factorial := new(big.Int).MulRange(1, 100)
	sum := 0
	for _, digit := range factorial.String() {
		sum += int(digit - '0')
	}
	fmt.Println(sum)
}
