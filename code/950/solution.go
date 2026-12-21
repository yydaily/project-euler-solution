package main

import (
	"fmt"
)

const mod int64 = 1000000000

func price(gap, coins, d int64) int64 {
	if gap > 1001*coins {
		return coins + 1
	}
	lo, hi := int64(0), coins+1
	for hi-lo > 1 {
		mid := (lo + hi) / 2
		if mid*mid*d < gap*gap {
			lo = mid
		} else {
			hi = mid
		}
	}
	return hi
}

func treasure(n, coins, d int64) int64 {
	s := 2*coins + 2
	if s > n {
		s = n
	}
	pairs := s / 2
	total := coins*s - pairs*(pairs-1) - s%2*pairs
	var keep int64
	for s < n {
		gap := s - 2*coins
		var votes, cost int64
		for {
			cost = price(gap, coins, d)
			votes = (s - gap + 1) / 2
			if votes <= coins/cost {
				break
			}
			gap = s - 2*(coins/cost)
		}
		lost := gap - 1
		if lost > n-s {
			lost = n - s
		}
		a, b := lost, lost+1
		if a%2 == 0 {
			a /= 2
		} else {
			b /= 2
		}
		total = (total + lost%mod*keep + a%mod*(b%mod)) % mod
		s += gap
		if s <= n {
			keep = coins - votes*cost
			total += keep
		}
	}
	return total % mod
}

func solve() int64 {
	var total int64
	for c := int64(10); c <= 1000000; c *= 10 {
		total += treasure(10000000000000000, c+1, c+1)
	}
	return total % mod
}

func main() {
	fmt.Printf("%09d\n", solve())
}
