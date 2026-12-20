package main

import (
	"fmt"
	"math/big"
)

const mod int64 = 1000000007

func xor(a, b *big.Int) *big.Int       { return new(big.Int).Xor(a, b) }
func shift(a *big.Int, d int) *big.Int { return new(big.Int).Lsh(a, uint(d)) }
func remainder(a, b *big.Int) *big.Int {
	for a.BitLen() >= b.BitLen() {
		a = xor(a, shift(b, a.BitLen()-b.BitLen()))
	}
	return a
}
func multiply(a, b, modulus *big.Int) *big.Int {
	product := new(big.Int)
	for i := 0; i < b.BitLen(); i++ {
		if b.Bit(i) != 0 {
			product.Xor(product, shift(a, i))
		}
	}
	return remainder(product, modulus)
}
func solve(w, n int) int64 {
	prev, modulus := big.NewInt(0), big.NewInt(1)
	var u, v, ans int64 = 1, 1, 0
	for i := 0; i < w; i++ {
		prev, modulus = modulus, xor(xor(shift(modulus, 1), modulus), prev)
		v = 2 * v % mod
	}
	a, b := big.NewInt(0), big.NewInt(1)
	c, d := big.NewInt(1), remainder(big.NewInt(2), modulus)
	for i := 0; i < n; i++ {
		x, y := modulus, d
		for y.Sign() != 0 {
			x, y = y, remainder(x, y)
		}
		ways := v
		for j := x.BitLen() - 1; j > 0; j-- {
			ways = ways * ((mod + 1) / 2) % mod
		}
		ans = (ans + ways) % mod
		lower := xor(b, shift(a, 1))
		p := xor(multiply(a, d, modulus), multiply(lower, c, modulus))
		q := xor(multiply(b, d, modulus), multiply(a, c, modulus))
		a, b, c, d = c, d, p, q
		u, v = v, u*v%mod
	}
	return ans
}
func main() { fmt.Println(solve(199, 199)) }
