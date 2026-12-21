package main

import (
	"fmt"
)

func solve(q int64) int64 {
	square := make([]byte, q)
	for i := int64(1); i <= q/2; i++ {
		square[i*i%q] = 1
	}
	complement := square[q-2]
	var value int64
	for i := q - 1; i >= 0; i-- {
		bit := byte(i)
		if i >= 2 {
			bit = square[i-1]
		}
		value = (2*value + int64(bit^complement)) % 1000000007
	}
	return value
}

func main() {
	fmt.Println(solve(74207281))
}
