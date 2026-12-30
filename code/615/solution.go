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
	countUpTo := func(limit int64) int {
		count := 0
		var visit func(int64, int)
		visit = func(x int64, start int) {
			if x%2 != 0 {
				return
			}
			half := x / 2
			twice := 2 * limit / half
			children, _ := slices.BinarySearch(primes[start:], twice/2+1)
			count += children // All children, including leaves.
			if half%2 != 0 {
				return
			}
			for j := start; j < start+children; j++ {
				p := primes[j]
				if p*p > twice {
					break
				}
				visit(half*p, j)
			}
		}
		for x := unit; x <= limit; x *= 2 {
			count++
			visit(x, 0)
		}
		return count
	}
	lo, hi := unit-1, unit
	for countUpTo(hi) < rank {
		lo, hi = hi, min(2*hi, int64(rank)*unit)
	}
	for hi-lo > 1 {
		mid := (lo + hi) / 2
		if countUpTo(mid) >= rank {
			hi = mid
		} else {
			lo = mid
		}
	}
	answer, base := hi%mod, int64(2)
	for e := factors - shift; e > 0; e /= 2 {
		if e%2 == 1 {
			answer = answer * base % mod
		}
		base = base * base % mod
	}
	return answer
}

func main() { fmt.Println(solve(1000000, 1000000)) }
