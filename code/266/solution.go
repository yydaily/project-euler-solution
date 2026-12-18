package main

import (
	"fmt"
	"math/big"
	"sort"
)

func main() {
	var halves [2][]big.Int
	for i := range halves {
		halves[i] = make([]big.Int, 1, 1<<21)
		halves[i][0].SetInt64(1)
	}
	product := big.NewInt(1)
	side := 0
	for p := 2; p < 190; p++ {
		prime := true
		for q := 2; q*q <= p; q++ {
			if p%q == 0 {
				prime = false
				break
			}
		}
		if !prime {
			continue
		}
		factor := big.NewInt(int64(p))
		product.Mul(product, factor)
		values := halves[side]
		n := len(values)
		values = values[:2*n]
		for i := 0; i < n; i++ {
			values[n+i].Mul(&values[i], factor)
		}
		halves[side] = values
		side ^= 1
	}
	bound := new(big.Int).Sqrt(product)
	for _, v := range halves {
		sort.Slice(v, func(i, j int) bool { return v[i].Cmp(&v[j]) < 0 })
	}
	left, right := halves[0], halves[1]
	j := len(right) - 1
	var best, value big.Int
	for i := range left {
		x := &left[i]
		if x.Cmp(bound) > 0 {
			break
		}
		for value.Mul(x, &right[j]).Cmp(bound) > 0 {
			j--
		}
		if value.Cmp(&best) > 0 {
			best.Set(&value)
		}
	}
	fmt.Println(best.Mod(&best, big.NewInt(10000000000000000)))
}
