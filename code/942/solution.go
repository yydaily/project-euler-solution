package main

import (
	"fmt"
)

func solve(q int64) int64 {
	bits := make([]byte, (q+7)/8)
	bits[0] = 2
	for i := int64(1); i <= q/2; i++ {
		pos := i*i%q + 1
		if pos < q {
			bits[pos/8] |= 1 << (pos % 8)
		}
	}

	top, high := (q-1)/8, 1<<((q-1)%8)
	mask := byte(0)
	if int(bits[top])&high != 0 {
		mask = 255
	}
	value := int64(int(bits[top]^mask) & (2*high - 1))
	for i := top - 1; i >= 0; i-- {
		value = (256*value + int64(bits[i]^mask)) % 1000000007
	}
	return value
}

func main() {
	fmt.Println(solve(74207281))
}
