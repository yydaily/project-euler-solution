package main

import (
	"fmt"
	"math/big"
	"strings"
)

func solve(digits string) *big.Rat {
	count := []int64{0}
	value := make([]big.Int, 1)
	var prefix int64
	sum := 0
	for _, ch := range digits {
		limit := int(ch - '0')
		c := make([]int64, len(count)+9)
		v := make([]big.Int, len(c))
		var base, term big.Int
		for s, ways := range count {
			base.Mul(&value[s], big.NewInt(10))
			for d := 0; d <= 9; d++ {
				c[s+d] += ways
				term.SetInt64(int64(d) * ways)
				v[s+d].Add(&v[s+d], term.Add(&term, &base))
			}
		}
		for d := 0; d < limit; d++ {
			c[sum+d]++
			v[sum+d].Add(&v[sum+d], term.SetInt64(10*prefix+int64(d)))
		}
		prefix = 10*prefix + int64(limit)
		sum += limit
		count, value = c, v
	}
	value[sum].Add(&value[sum], big.NewInt(prefix))
	result := new(big.Rat)
	for s := 1; s < len(value); s++ {
		result.Add(result, new(big.Rat).SetFrac(&value[s], big.NewInt(int64(s))))
	}
	return result
}
func main() {
	x := new(big.Float).SetPrec(192).SetRat(solve("1234567890123456789"))
	fmt.Println(strings.Replace(x.Text('e', 12), "e+", "e", 1))
}
