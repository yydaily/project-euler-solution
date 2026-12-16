package main

import "fmt"

func longestPrimeSum(limit int) int {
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
	maxLength := 0
	for p := 2; p < limit; p++ {
		if !composite[p] {
			sum := prefix[len(prefix)-1] + int64(p)
			prefix = append(prefix, sum)
			if sum < int64(limit) {
				maxLength++
			}
		}
	}

	for length := maxLength; length > 0; length-- {
		for end := length; end < len(prefix); end++ {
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
