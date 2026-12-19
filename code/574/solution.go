package main

import (
	"fmt"
	"math/big"
	"sort"
)

func sums(weights []*big.Int, mod *big.Int) []*big.Int {
	values := []*big.Int{big.NewInt(0)}
	for _, w := range weights {
		for _, v := range values {
			t := new(big.Int).Add(v, w)
			values = append(values, t.Mod(t, mod))
		}
	}
	return values
}

func verify(p int64, primes []int64) *big.Int {
	prime, mod := big.NewInt(p), big.NewInt(1)
	for _, q := range primes {
		if q*q >= p {
			break
		}
		mod.Mul(mod, big.NewInt(q))
	}
	if mod.Cmp(big.NewInt(p*p)) <= 0 {
		m := mod.Int64()
		for a := (p + 1) / 2; a <= p+m; a++ {
			if a%p != 0 && a*(a-p)%m == 0 {
				return big.NewInt(a)
			}
		}
	}
	var weights []*big.Int
	for _, q := range primes {
		if q*q >= p {
			break
		}
		factor := big.NewInt(q)
		m := new(big.Int).Quo(mod, factor)
		t := new(big.Int).ModInverse(m, factor)
		t.Mul(t, prime).Mod(t, factor)
		weights = append(weights, t.Mul(t, m))
	}
	mid := len(weights) / 2
	right := sums(weights[mid:], mod)
	sort.Slice(right, func(i, j int) bool { return right[i].Cmp(right[j]) < 0 })
	best := mod
	for _, x := range sums(weights[:mid], mod) {
		for _, offset := range []*big.Int{x, new(big.Int).Sub(x, mod)} {
			threshold := new(big.Int).Sub(prime, offset)
			i := sort.Search(len(right), func(j int) bool { return right[j].Cmp(threshold) > 0 })
			for ; i < len(right); i++ {
				a := new(big.Int).Add(offset, right[i])
				if new(big.Int).Mod(a, prime).Sign() != 0 {
					if a.Cmp(best) < 0 {
						best = a
					}
					break
				}
			}
		}
	}
	return best
}
func main() {
	var primes []int64
	total := big.NewInt(0)
	for p := int64(2); p < 3800; p++ {
		prime := true
		for _, q := range primes {
			if q*q > p {
				break
			}
			if p%q == 0 {
				prime = false
				break
			}
		}
		if prime {
			primes = append(primes, p)
			total.Add(total, verify(p, primes))
		}
	}
	fmt.Println(total)
}
