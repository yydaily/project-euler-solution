package main

import (
	"fmt"
	"math/big"
)

func solve(n, m int) int64 {
	limit := (60*n + m - 1) / m
	if n-m < limit {
		limit = n - m
	}
	phi := make([]int, limit+1)
	for i := range phi {
		phi[i] = i
	}
	for p := 2; p <= limit; p++ {
		if phi[p] == p {
			for j := p; j <= limit; j += p {
				phi[j] -= phi[j] / p
			}
		}
	}
	unit := big.NewInt(1_000_000_000_000_000_000)
	weight := new(big.Int).Mul(unit, big.NewInt(1000000))
	var total, t big.Int
	for k := 1; k <= limit; k++ {
		weight.Mul(weight, t.SetInt64(int64(n-m-k+1)))
		weight.Quo(weight, t.SetInt64(int64(n-k+1)))
		t.SetInt64(int64(phi[k]))
		total.Add(&total, t.Mul(&t, weight))
	}
	total.Add(&total, t.Rsh(unit, 1))
	return total.Quo(&total, unit).Int64()
}
func main() { v := solve(12345678, 12345); fmt.Printf("%d.%06d\n", v/1000000, v%1000000) }
