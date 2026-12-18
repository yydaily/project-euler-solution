package main

import (
	"fmt"
	"sort"
)

const limit int64 = 100000000000
const bound = int(limit / (7 * 9 * 13 * 19))
const capLimit = bound / 31

var primes []int64
var prefix = []int64{0}

func search(start, remaining int, budget int64, sums []int64) int64 {
	var total int64
	for i := start; i+remaining <= len(primes); i++ {
		p := primes[i]
		minimum := p
		for j := 1; j < remaining && minimum <= budget; j++ {
			minimum *= p
		}
		if minimum > budget {
			break
		}
		if remaining == 1 && p*p > budget {
			// Larger primes occur only once. Sum equal quotients in blocks.
			for i < len(primes) && primes[i] <= budget {
				q := budget / primes[i]
				end := sort.Search(len(primes), func(k int) bool { return primes[k] > budget/q })
				total += (prefix[end] - prefix[i]) * sums[q]
				i = end
			}
			break
		}
		for power := p; power <= budget; power *= p {
			q := budget / power
			if remaining == 1 {
				total += power * sums[q]
			} else {
				total += power * search(i+1, remaining-1, q, sums)
			}
		}
	}
	return total
}

func main() {
	composite := make([]bool, bound+1)
	blocked := make([]bool, capLimit+1)
	for p := 2; p*p <= bound; p++ {
		if !composite[p] {
			for j := p * p; j <= bound; j += p {
				composite[j] = true
			}
		}
	}
	for p := 7; p <= bound; p += 3 {
		if composite[p] {
			continue
		}
		primes = append(primes, int64(p))
		prefix = append(prefix, prefix[len(prefix)-1]+int64(p))
		for j := p; j <= capLimit; j += p {
			blocked[j] = true
		}
	}
	// With 9 already selected, extra powers of 3 are unrestricted.
	plain := make([]int64, capLimit+1)
	withNine := make([]int64, capLimit+1)
	for i := 1; i <= capLimit; i++ {
		value := int64(i)
		if blocked[i] {
			value = 0
		}
		withNine[i] = withNine[i-1] + value
		if i%9 == 0 {
			value = 0
		}
		plain[i] = plain[i-1] + value
	}
	fmt.Println(search(0, 5, limit, plain) + 9*search(0, 4, limit/9, withNine))
}
