package main

import (
	"fmt"
	"math/big"
)

func scaled(m int64) *big.Int {
	// Weights from [x^5] (1+x)^5 (3x+5x^2+5x^3+3x^4+x^5)^j.
	weight := []int64{1, 131, 733, 1305, 945, 243}
	sum := big.NewInt(1)
	for j := int64(1); j <= 5; j++ {
		term := new(big.Int).Binomial(m, j)
		term.Mul(term, big.NewInt(weight[j]))
		sum.Add(sum, term)
	}
	return sum
}

func solve(m int64) string { return scaled(m).Text(7)[:10] }

func main() {
	fmt.Println(solve(142857))
}
