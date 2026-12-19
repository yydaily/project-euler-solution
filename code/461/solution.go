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

func solve(n int) int {
	v := []int64{0}
	for v[len(v)-1] <= pi {
		v = append(v, value(len(v), n))
	}
	// A single term above pi bounds both pair sums.
	size, last := 0, len(v)-1
	end := make([]int, len(v))
	for i, j := 0, last; i <= j; i++ {
		for v[i]+v[j] > v[last] {
			j--
		}
		end[i] = j
		if j >= i {
			size += j - i + 1
		}
	}
	sums := make([]int64, 0, size)
	for i, a := range v {
		for j := i; j <= end[i]; j++ {
			sums = append(sums, a+v[j])
		}
	}
	slices.Sort(sums)
	best := pi
	var left, right int64
	for i, j := 0, size-1; i <= j; {
		diff := sums[i] + sums[j] - pi
		if diff > -best && diff < best {
			best = max(diff, -diff)
			left, right = sums[i], sums[j]
		}
		if diff < 0 {
			i++
		} else {
			j--
		}
	}
	return squares(v, left) + squares(v, right)
}

func main() { fmt.Println(solve(10000)) }
