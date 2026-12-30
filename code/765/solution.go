package main

import (
	"fmt"
	"math/big"
)

func power(a, n int64) *big.Int { return new(big.Int).Exp(big.NewInt(a), big.NewInt(n), nil) }
func main() {
	const n = 1000
	budget := power(2, n)
	budget.Quo(budget, power(10, 12))
	var sum, factor big.Int
	ways := big.NewInt(1)
	three := big.NewInt(3)
	for j := int64(0); budget.Sign() > 0; j++ {
		// Both budget and ways include the factor 2^j.
		sum.Mul(&sum, three)
		if ways.Cmp(budget) >= 0 {
			sum.Add(&sum, budget)
			sum.Mul(&sum, power(3, n-j))
			break
		}
		sum.Add(&sum, ways)
		budget.Sub(budget, ways)
		budget.Lsh(budget, 1)
		ways.Mul(ways, factor.SetInt64(2*(n-j)))
		ways.Quo(ways, factor.SetInt64(j+1))
	}
	fmt.Println(new(big.Rat).SetFrac(&sum, power(5, n)).FloatString(10))
}
