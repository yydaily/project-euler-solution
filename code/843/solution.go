package main

import (
	"fmt"
	"math/big"
	"sort"
)

func bound(n int) int64 {
	odd := int64(n)
	for odd%2 == 0 {
		odd /= 2
	}
	if odd == 1 {
		return 1
	}
	power := int64(2)
	for power%odd != 1 && power%odd != odd-1 {
		power *= 2
	}
	return (power - 1) * (int64(n) / odd)
}

func divisors(v int64) []int64 {
	out := []int64{1}
	for p := int64(2); v > 1; p++ {
		if p*p > v {
			p = v
		}
		size, power := len(out), int64(1)
		for v%p == 0 {
			v /= p
			power *= p
			for _, d := range out[:size] {
				out = append(out, d*power)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func fixedCount(n int, steps int64) *big.Int {
	one, v := big.NewInt(1), big.NewInt(1)
	mask := new(big.Int).Lsh(one, uint(n))
	mask.Sub(mask, one)
	shift := 1
	for steps > 0 {
		if steps%2 == 1 {
			s, t := uint(shift), uint(n-shift)
			left := new(big.Int).Lsh(v, s)
			left.Or(left, new(big.Int).Rsh(v, t))
			right := new(big.Int).Rsh(v, s)
			right.Or(right, new(big.Int).Lsh(v, t))
			v.Xor(left, right).And(v, mask)
		}
		steps /= 2
		shift = 2 * shift % n
	}
	a := new(big.Int).Lsh(one, uint(n))
	a.Or(a, one)
	b := v.Xor(v, one)
	for b.Sign() != 0 {
		if a.BitLen() < b.BitLen() {
			a, b = b, a
		}
		if b.Sign() != 0 {
			a.Xor(a, new(big.Int).Lsh(b, uint(a.BitLen()-b.BitLen())))
		}
	}
	return new(big.Int).Lsh(one, uint(a.BitLen()-1))
}

func solve(limit int) int64 {
	periods := make(map[int64]bool)
	for n := 3; n <= limit; n++ {
		counts := make(map[int64]*big.Int)
		for _, k := range divisors(bound(n)) {
			exact := fixedCount(n, k)
			for d, v := range counts {
				if k%d == 0 {
					exact.Sub(exact, v)
				}
			}
			if exact.Sign() > 0 {
				counts[k] = exact
				periods[k] = true
			}
		}
	}
	var total int64
	for k := range periods {
		total += k
	}
	return total
}

func main() {
	fmt.Println(solve(100))
}
