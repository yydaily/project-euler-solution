package main

import (
	"fmt"
	"math/big"
	"slices"
)

const mod = 1000000007

type divisor struct {
	value  *big.Int
	weight int64
}

func prefix(a, b []divisor, bound *big.Int) int64 {
	var product big.Int
	j := 0
	var total, subtotal int64
	for i := len(a) - 1; i >= 0; i-- {
		x := a[i]
		for j < len(b) && product.Mul(x.value, b[j].value).Cmp(bound) <= 0 {
			subtotal = (subtotal + b[j].weight) % mod
			j++
		}
		total = (total + x.weight*subtotal) % mod
	}
	return total
}
func solve() int64 {
	a, b := []divisor{{big.NewInt(1), 1}}, []divisor{{big.NewInt(1), 1}}
	for p := 2; p <= 70; p++ {
		prime := true
		for d := 2; d*d <= p; d++ {
			if p%d == 0 {
				prime = false
			}
		}
		if !prime {
			continue
		}
		e := 0
		for q := 70 / p; q > 0; q /= p {
			e += q
		}
		if len(a) > len(b) {
			a, b = b, a
		}
		size := len(a)
		a = slices.Grow(a, size*e)
		factor := big.NewInt(int64(p))
		for i := 0; i < size*e; i++ {
			x := a[i]
			a = append(a, divisor{new(big.Int).Mul(x.value, factor), -int64(p) * x.weight % mod})
		}
	}
	less := func(x, y divisor) int { return x.value.Cmp(y.value) }
	slices.SortFunc(a, less)
	slices.SortFunc(b, less)
	high := new(big.Int).Exp(big.NewInt(10), big.NewInt(60), nil)
	low := new(big.Int).Exp(big.NewInt(10), big.NewInt(20), nil)
	result := prefix(a, b, high) - prefix(a, b, low.Sub(low, big.NewInt(1)))
	return (result%mod + mod) % mod
}
func main() { fmt.Println(solve()) }
