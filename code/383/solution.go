package main

import "fmt"

type state struct {
	bound         int64
	budget, carry int
	first         bool
}

var memo = make(map[state]int64)

func count(bound int64, budget, carry int, first bool) int64 {
	if budget < 0 {
		return 0
	}
	if bound == 0 {
		if first {
			return 0
		}
		return 1
	}
	key := state{bound, budget, carry, first}
	if v, ok := memo[key]; ok {
		return v
	}
	var total int64
	// The first digit must be nonzero after removing trailing base-five zeros.
	for d := 0; d <= 4 && int64(d) <= bound; d++ {
		if first && d == 0 {
			continue
		}
		out := (2*d + carry) / 5
		total += count((bound-int64(d))/5, budget-out, out, false)
	}
	memo[key] = total
	return total
}

func solve(n int64) int64 {
	var total int64
	for zeros := 1; n >= 5; zeros++ {
		n /= 5
		total += count(n, zeros-1, 0, true)
	}
	return total
}

func main() { fmt.Println(solve(1_000_000_000_000_000_000)) }
