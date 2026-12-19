package main

import (
	"fmt"
	"math"
	"math/big"
)

func solve(exponent int64) int {
	limit := new(big.Int).Exp(big.NewInt(10), big.NewInt(exponent), nil)
	limit.Lsh(limit, 1)
	total := 0
	for d := int64(1); d <= 100; d++ {
		for seed := int64(1); seed <= d; seed++ {
			square := d*d + 3*seed*seed
			root := int64(math.Sqrt(float64(square)))
			if root*root != square {
				continue
			}
			x, y := big.NewInt(root), big.NewInt(seed)
			for {
				next := new(big.Int).Lsh(x, 1)
				next.Add(next, new(big.Int).Mul(y, big.NewInt(3)))
				if next.Cmp(limit) > 0 {
					break
				}
				y.Lsh(y, 1).Add(y, x)
				x = next
				if x.Bit(0) == 0 {
					total++
				}
			}
		}
	}
	return total
}
func main() { fmt.Println(solve(100)) }
