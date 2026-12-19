package main

import (
	"fmt"
	"math"
	"math/big"
)

func abs(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

func closest(d, limit int64) int64 {
	root := int64(math.Sqrt(float64(d)))
	var a, m, den int64 = root, 0, 1
	var p, q, u, v int64 = 1, 0, 0, 1
	for q <= 2*limit {
		u, p = p, a*p+u
		v, q = q, a*q+v
		m = den*a - m
		den = (d - m*m) / den
		a = (root + m) / den
	}
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(21), nil)
	pi, _ := new(big.Int).SetString("3141592653589793238462", 10)
	num, mod := big.NewInt(p), big.NewInt(q)
	inverse := new(big.Int).ModInverse(num, mod)
	rem := new(big.Int)
	c := new(big.Int)
	c.QuoRem(pi.Mul(pi, mod), scale, rem)
	fraction, _ := new(big.Rat).SetFrac(rem, scale).Float64()
	diff := new(big.Int).Mul(mod, mod)
	diff.Mul(diff, big.NewInt(d)).Sub(diff, new(big.Int).Mul(num, num))
	delta := float64(diff.Int64()) / (float64(q)*math.Sqrt(float64(d)) + float64(p))
	best := math.Inf(1)
	var answer int64
	for r := int64(0); float64(r) <= best+2; r++ {
		for _, t := range []int64{c.Int64() - r, c.Int64() + r + 1} {
			tmp := new(big.Int).Mul(big.NewInt(t), inverse)
			b := tmp.Mod(tmp, mod).Int64()
			if 2*b > q {
				b -= q
			}
			tmp.Mul(num, big.NewInt(b))
			a = tmp.Sub(big.NewInt(t), tmp).Quo(tmp, mod).Int64()
			if abs(b) > limit || abs(a) > limit {
				continue
			}
			err := math.Abs(float64(t-c.Int64()) - fraction + float64(b)*delta)
			if err < best {
				best = err
				answer = abs(a)
			}
		}
	}
	return answer
}
func main() {
	var total int64
	for d := int64(2); d < 100; d++ {
		root := int64(math.Sqrt(float64(d)))
		if root*root != d {
			total += closest(d, 10000000000000)
		}
	}
	fmt.Println(total)
}
