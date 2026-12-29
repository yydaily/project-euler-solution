package main

import (
	"fmt"
	"slices"
)

func group(value, limit int) []int {
	var primes []int
	rest := value
	for p := 2; p*p <= rest; p++ {
		if rest%p != 0 {
			continue
		}
		rest /= p
		if rest%p == 0 {
			return nil // A radical cannot contain a squared prime.
		}
		primes = append(primes, p)
	}
	if rest > 1 {
		primes = append(primes, rest)
	}

	members := []int{value}
	for _, p := range primes {
		// Include entries appended during this pass to generate higher powers.
		bound := limit / p
		for i := 0; i < len(members); i++ {
			if members[i] <= bound {
				members = append(members, members[i]*p)
			}
		}
	}
	return members
}

func main() {
	const limit, target = 100_000, 10_000
	rank := target
	for value := 1; value <= target; value++ {
		members := group(value, limit)
		if rank <= len(members) {
			slices.Sort(members)
			fmt.Println(members[rank-1])
			return
		}
		rank -= len(members)
	}
}
