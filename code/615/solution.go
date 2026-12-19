package main

import (
	"fmt"
	"slices"
)

func solve(factors, rank int) int64 {
	const mod = 123454321
	composite := make([]bool, 2*rank+1)
	var primes []int64
	for p := 3; p <= 2*rank; p += 2 {
		if composite[p] {
			continue
		}
		primes = append(primes, int64(p))
		if p <= 2*rank/p {
			for i := p * p; i <= 2*rank; i += 2 * p {
				composite[i] = true
			}
		}
	}
	// At most 34 odd factors when rank <= 10^6.
	shift := min(factors, 34)
	unit := int64(1) << shift
	var values []int64
	for bound := int64(1); ; bound = min(2*bound, int64(rank)) {
		limit := bound * unit
		values = values[:0]
		var visit func(int64, int)
		visit = func(x int64, start int) {
			values = append(values, x)
			if x%2 != 0 {
				return
			}
			half := x / 2
			largest := limit / half
			for j := start; j < len(primes) && primes[j] <= largest; j++ {
				visit(half*primes[j], j)
			}
		}
		for x := unit; x <= limit; x *= 2 {
			visit(x, 0)
		}
		if len(values) < rank {
			continue
		}
		slices.Sort(values)
		answer, base := values[rank-1]%mod, int64(2)
		for e := factors - shift; e > 0; e /= 2 {
			if e%2 == 1 {
				answer = answer * base % mod
			}
			base = base * base % mod
		}
		return answer
	}
}
func main() { fmt.Println(solve(1000000, 1000000)) }
