package main

import (
	"fmt"
	"math/big"
)

const limit = 2_000_000

var prefix = make([]int64, limit+1)
var memo = make(map[int64]int64)

func sieve() {
	composite := make([]bool, limit+1)
	for i := 1; i <= limit; i++ {
		prefix[i] = 1
	}
	for p := int64(2); p <= limit; p++ {
		if composite[p] {
			continue
		}
		for i := p; i <= limit; i += p {
			prefix[i] = -prefix[i]
			composite[i] = true
		}
		for i := p * p; i <= limit; i += p * p {
			prefix[i] = 0
		}
	}
	for i := 1; i <= limit; i++ {
		prefix[i] += prefix[i-1]
	}
}

func mertens(x int64) int64 {
	if x <= limit {
		return prefix[x]
	}
	if v, ok := memo[x]; ok {
		return v
	}
	result := int64(1)
	for left := int64(2); left <= x; {
		q := x / left
		right := x / q
		result -= (right - left + 1) * mertens(q)
		left = right + 1
	}
	memo[x] = result
	return result
}

func main() {
	sieve()
	const n int64 = 10_000_000_000
	var total, side, term, weight big.Int
	one := big.NewInt(1)
	var previous int64
	// Sum mu(d) times the number of nonzero points divisible by d.
	for left := int64(1); left <= n; {
		q := n / left
		right := n / q
		current := mertens(right)
		side.SetInt64(q + 1)
		term.Mul(&side, &side).Mul(&term, &side).Sub(&term, one)
		weight.SetInt64(current - previous)
		total.Add(&total, term.Mul(&term, &weight))
		previous, left = current, right+1
	}
	digits := total.String()
	fmt.Println(digits[:9] + digits[len(digits)-9:])
}
