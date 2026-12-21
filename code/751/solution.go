package main

import (
	"fmt"
	"math/big"
)

func solve() string {
	prefix, scale := big.NewInt(2), big.NewInt(1)
	slope, offset := big.NewInt(1), big.NewInt(0)
	a, places := int64(2), 0
	for places < 25 {
		slope.Mul(slope, big.NewInt(a))
		offset.Add(offset, big.NewInt(1-a)).Mul(offset, big.NewInt(a))
		choice := int64(0)
		for k := a; k < 2*a; k++ {
			base := int64(10)
			for base <= k {
				base *= 10
			}
			den := new(big.Int).Mul(scale, big.NewInt(base))
			value := new(big.Int).Mul(prefix, big.NewInt(base))
			value.Add(value, big.NewInt(k))
			low := new(big.Int).Sub(offset, big.NewInt(k))
			low.Mul(low, den).Add(low, new(big.Int).Mul(slope, value))
			if low.Cmp(den) < 0 && low.Add(low, slope).Sign() > 0 {
				if choice != 0 {
					panic("Ambiguous prefix")
				}
				choice = k
			}
		}
		if choice == 0 {
			panic("No prefix")
		}
		a = choice
		for k := a; k > 0; k /= 10 {
			prefix.Mul(prefix, big.NewInt(10))
			scale.Mul(scale, big.NewInt(10))
			places++
		}
		prefix.Add(prefix, big.NewInt(a))
	}
	for ; places > 25; places-- {
		prefix.Quo(prefix, big.NewInt(10))
	}
	s := prefix.Add(prefix, big.NewInt(5)).Quo(prefix, big.NewInt(10)).String()
	return s[:1] + "." + s[1:]
}
func main() { fmt.Println(solve()) }
