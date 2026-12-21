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
	var sum, ways, term big.Int
	for j := int64(0); budget.Sign() > 0; j++ {
		ways.Binomial(n, j)
		if ways.Cmp(budget) > 0 {
			ways.Set(budget)
		}
		budget.Sub(budget, &ways)
		term.Lsh(&ways, uint(j))
		sum.Add(&sum, term.Mul(&term, power(3, n-j)))
	}
	fmt.Println(new(big.Rat).SetFrac(&sum, power(5, n)).FloatString(10))
}
