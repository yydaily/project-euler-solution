package main

import (
	"fmt"
	"math/big"
)

const mod = 136101521

func value(k int64, i, j int) *big.Int {
	x, y := big.NewInt(0), big.NewInt(1)
	factor := big.NewInt(4*k + 2)
	var left big.Int
	for r := 1; r < j; r++ {
		if r == i {
			left.Set(y)
		}
		next := new(big.Int).Mul(factor, y)
		x, y = y, next.Sub(next, x)
	}
	t := new(big.Int).Mul(big.NewInt(k), big.NewInt(k+1))
	t.Rsh(t, 1)
	return t.Mul(t, &left).Mul(t, y)
}

func subtotal(i, j int, limit *big.Int) int64 {
	lo, hi := int64(0), int64(1)
	for value(hi, i, j).Cmp(limit) <= 0 {
		lo, hi = hi, hi*2
	}
	for hi-lo > 1 {
		mid := (hi + lo) / 2
		if value(mid, i, j).Cmp(limit) <= 0 {
			lo = mid
		} else {
			hi = mid
		}
	}
	size := i + j + 1
	if lo < int64(size) {
		size = int(lo)
	}
	row := make([]int64, size)
	m := big.NewInt(mod)
	for k := range row {
		v := value(int64(k+1), i, j)
		row[k] = v.Mod(v, m).Int64()
	}
	var total int64
	for r := range row {
		choose := new(big.Int).Binomial(lo, int64(r+1))
		total = (total + choose.Mod(choose, m).Int64()*row[0]) % mod
		for s := 0; s+1 < size-r; s++ {
			row[s] = (row[s+1] - row[s] + mod) % mod
		}
	}
	return total
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func solve() int64 {
	limit := new(big.Int).Exp(big.NewInt(10), big.NewInt(35), nil)
	var total int64
	for j := 2; value(1, 1, j).Cmp(limit) <= 0; j++ {
		for i := 1; i < j; i++ {
			if gcd(i, j) == 1 {
				total += subtotal(i, j, limit)
			}
		}
	}
	return total % mod
}

func main() {
	fmt.Println(solve())
}
