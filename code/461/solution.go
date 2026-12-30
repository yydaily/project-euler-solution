package main

import (
	"fmt"
	"math/big"
	"slices"
)

const pi int64 = 3141592653589793238

// Sum the exponential series with ten extra guard digits.
func value(k, n int) int64 {
	term := new(big.Int).Exp(big.NewInt(10), big.NewInt(28), nil)
	sum := new(big.Int)
	for i := 1; term.Sign() != 0; i++ {
		term.Mul(term, big.NewInt(int64(k)))
		term.Quo(term, big.NewInt(int64(n*i)))
		sum.Add(sum, term)
	}
	return sum.Quo(sum, big.NewInt(10000000000)).Int64()
}

func squares(v []int64, total int64) int {
	j := len(v) - 1
	for i := 0; i <= j; i++ {
		for v[i]+v[j] > total {
			j--
		}
		if v[i]+v[j] == total {
			return i*i + j*j
		}
	}
	panic("missing pair")
}

func pairs(v []int64, lo, hi int64) []int64 {
	begin, end := make([]int, len(v)), make([]int, len(v))
	l, r, size := len(v), len(v), 0
	for i, a := range v {
		for l > 0 && a+v[l-1] >= lo {
			l--
		}
		for r > 0 && a+v[r-1] > hi {
			r--
		}
		begin[i], end[i] = max(i, l), r
		size += max(0, r-begin[i])
	}
	sums := make([]int64, 0, size)
	for i, a := range v {
		for j := begin[i]; j < end[i]; j++ {
			sums = append(sums, a+v[j])
		}
	}
	slices.Sort(sums)
	return sums
}

func solve(n int) int {
	v := []int64{0}
	for v[len(v)-1] <= pi {
		v = append(v, value(len(v), n))
	}
	limit := v[len(v)-1]
	best, left, right := limit-pi, int64(0), limit
	// Only the smaller pair needs to be partitioned.
	step := limit/2/int64(1+n/160) + 1
	for lo := int64(0); lo <= limit/2 && best > 0; lo += step {
		hi := min(limit/2, lo+step-1)
		a := pairs(v, lo, hi)
		b := pairs(v, pi-hi-best, pi-lo+best)
		for i, j := 0, len(b)-1; i < len(a) && j >= 0; {
			diff := a[i] + b[j] - pi
			if diff > -best && diff < best {
				best = max(diff, -diff)
				left, right = a[i], b[j]
			}
			if diff < 0 {
				i++
			} else {
				j--
			}
		}
	}
	return squares(v, left) + squares(v, right)
}

func main() { fmt.Println(solve(10000)) }
