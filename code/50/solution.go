package main

import "fmt"

func longestPrimeSum(limit int) int {
	if limit <= 2 {
		return 0
	}

	composite := make([]bool, limit)
	for p := 2; p*p < limit; p++ {
		if !composite[p] {
			for m := p * p; m < limit; m += p {
				composite[m] = true
			}
		}
	}

	// The first k primes give the smallest possible sum of length k.
	prefix := []int64{0}
	p := 2
	for p < limit && prefix[len(prefix)-1] < int64(limit) {
		if !composite[p] {
			prefix = append(prefix, prefix[len(prefix)-1]+int64(p))
		}
		p++
	}
	maxLength := len(prefix) - 1
	if prefix[maxLength] >= int64(limit) {
		maxLength--
	}

	for length := maxLength; length > 0; length-- {
		for end := length; ; end++ {
			// Extend the shared prefix only when the window needs another prime.
			if end == len(prefix) {
				for p < limit && composite[p] {
					p++
				}
				if p == limit {
					break
				}
				prefix = append(prefix, prefix[end-1]+int64(p))
				p++
			}
			sum := prefix[end] - prefix[end-length]
			if sum >= int64(limit) {
				break // Moving a fixed-length window right only increases its sum.
			}
			if !composite[sum] {
				return int(sum)
			}
		}
	}
	return 0
}

func main() {
	fmt.Println(longestPrimeSum(1_000_000))
}
