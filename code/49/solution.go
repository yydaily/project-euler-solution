package main

import (
	"fmt"
	"slices"
	"strconv"
)

func main() {
	const limit = 10_000
	var composite [limit]bool
	for p := 2; p*p < limit; p++ {
		if !composite[p] {
			for m := p * p; m < limit; m += p {
				composite[m] = true
			}
		}
	}

	groups := make(map[string]map[int]bool)
	for c := 1001; c < limit; c += 2 {
		if composite[c] {
			continue
		}

		digits := []byte(strconv.Itoa(c))
		slices.Sort(digits)
		key := string(digits)
		group := groups[key]
		if group == nil {
			group = make(map[int]bool)
			groups[key] = group
		}

		// Both endpoints are odd. The midpoint must be an earlier prime in this group.
		for a := range group {
			b := (a + c) / 2
			if group[b] && !(a == 1487 && c == 8147) {
				fmt.Printf("%d%d%d\n", a, b, c)
				return
			}
		}
		group[c] = true
	}
}
