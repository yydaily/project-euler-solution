package main

import (
	"fmt"
	"math/bits"
)

const mod uint64 = 1000000000000000

func mul(a, b uint64) uint64 {
	hi, lo := bits.Mul64(a, b)
	_, r := bits.Div64(hi, lo, mod)
	return r
}

func powerOfTwo(e uint64) uint64 {
	value, base := uint64(1), uint64(2)
	for e > 0 {
		if e%2 == 1 {
			value = mul(value, base)
		}
		base = mul(base, base)
		e /= 2
	}
	return value
}

func solve() uint64 {
	// Height 4 fixes the residue modulo 2^15, then one factor of 5 per level.
	tower := uint64(1)
	for h := 1; h <= 4+15; h++ {
		tower = powerOfTwo(tower)
	}
	return (tower + mod - 3) % mod
}

func main() {
	fmt.Println(solve())
}
