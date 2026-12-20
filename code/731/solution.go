package main

import (
	"fmt"
	"math/big"
)

func digits(n int64) int64 {
	end := n + 9
	total, remainder, d := int64(0), int64(0), int64(3)
	for ; d <= end; d *= 3 {
		modulus := new(big.Int).Mul(big.NewInt(d), big.NewInt(10000000000))
		value := new(big.Int).Exp(big.NewInt(10), big.NewInt(end-d), modulus)
		var rem big.Int
		value.QuoRem(value, big.NewInt(d), &rem)
		total += value.Int64()
		remainder = 3*remainder + rem.Int64()
	}
	return (total + remainder/(d/3)) % 10000000000
}
func main() { fmt.Printf("%010d\n", digits(10_000_000_000_000_000)) }
