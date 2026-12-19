package main

import (
	"fmt"
	"math/big"
	"slices"
	"sort"
)

const bound = 1_000_000_000_000_000_000

func divisors(lo, hi int64) []int64 {
	values := []int64{1}
	for p := lo; p <= hi; p++ {
		prime := true
		for j := int64(2); j*j <= p; j++ {
			if p%j == 0 {
				prime = false
			}
		}
		if !prime {
			continue
		}
		e := 0
		for n := 43 / p; n > 0; n /= p {
			e += int(n)
		}
		for _, v := range values {
			for j := 0; j < e && v <= bound/p; j++ {
				v *= p
				values = append(values, v)
			}
		}
	}
	slices.Sort(values)
	return values
}

func mul(a, b int64) *big.Int { return new(big.Int).Mul(big.NewInt(a), big.NewInt(b)) }

func main() {
	n := new(big.Int).MulRange(1, 43)
	left, right := divisors(2, 7), divisors(8, 43)
	root, upper := int64(1), int64(bound)
	for upper-root > 1 {
		mid := (root + upper) / 2
		if new(big.Int).Exp(big.NewInt(mid), big.NewInt(3), nil).Cmp(n) <= 0 {
			root = mid
		} else {
			upper = mid
		}
	}
	for width := root / 100000; width < root; width *= 2 {
		low, high := root-width, root+width
		var near []int64
		for _, x := range left {
			i := sort.Search(len(right), func(i int) bool { return right[i] >= (low+x-1)/x })
			for ; i < len(right) && right[i] <= high/x; i++ {
				near = append(near, x*right[i])
			}
		}
		slices.Sort(near)
		var a, b, c int64
		for i, first := range near {
			if first > root {
				break
			}
			product := new(big.Int).Quo(n, big.NewInt(first))
			for _, middle := range near[i:] {
				if mul(middle, middle).Cmp(product) > 0 {
					break
				}
				last, rem := new(big.Int).QuoRem(product, big.NewInt(middle), new(big.Int))
				if rem.Sign() != 0 || last.Cmp(big.NewInt(high)) > 0 {
					continue
				}
				if a == 0 || mul(last.Int64(), a).Cmp(mul(c, first)) < 0 {
					a, b, c = first, middle, last.Int64()
				}
			}
		}
		if a != 0 && mul(low, c).Cmp(mul(root, a)) <= 0 && mul(high, a).Cmp(mul(root+1, c)) >= 0 {
			fmt.Println(a + b + c)
			return
		}
	}
	panic("search bound exhausted")
}
