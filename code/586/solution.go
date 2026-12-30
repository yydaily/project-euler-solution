package main

import (
	"fmt"
	"sort"
)

const limit = 4000000
const baseLimit = 100000

var split []int64
var cost [82]int

func fits(x, p int64, e int) bool {
	for e > 0 && x > 0 {
		x /= p
		e--
	}
	return x > 0
}

func search(x int64, i, t int) int64 {
	if t == 2 {
		return int64(max(0, sort.Search(len(split), func(j int) bool { return split[j] > x })-i))
	}
	var total int64
	for ; i < len(split); i++ {
		p := split[i]
		if !fits(x, p, cost[t]) {
			break
		}
		rest := x / p
		for d := 2; d <= t && rest > 0; d++ {
			if t%d == 0 {
				if d == t {
					total++
				} else if fits(rest, p, cost[t/d]) {
					total += search(rest, i+1, t/d)
				}
			}
			rest /= p
		}
	}
	return total
}

func solve(n int64, r int) int64 {
	// Two is allowed in q and never belongs in split.
	composite := make([]bool, limit/2+1)
	var excluded [317]bool
	split = nil
	for p := 3; p <= limit; p += 2 {
		if composite[p/2] {
			continue
		}
		if p <= limit/p {
			for j := p * p; j <= limit; j += 2 * p {
				composite[j/2] = true
			}
		}
		if p%5 == 1 || p%5 == 4 {
			split = append(split, int64(p))
		}
		if p%5 != 2 && p%5 != 3 {
			for j := p; j <= 316; j += p {
				excluded[j] = true
			}
		}
	}
	for t := 2; t <= 2*r+1; t++ {
		cost[t] = t - 1
		for d := 2; d < t; d++ {
			if t%d == 0 {
				cost[t] = min(cost[t], d-1+cost[t/d])
			}
		}
	}
	var total int64
	for q := 1; q*q <= baseLimit; q++ {
		if excluded[q] {
			continue
		}
		for base := int64(q * q); base <= baseLimit; base *= 5 {
			total += search(n/base, 0, 2*r) + search(n/base, 0, 2*r+1)
		}
	}
	return total
}
func main() { fmt.Println(solve(1000000000000000, 40)) }
