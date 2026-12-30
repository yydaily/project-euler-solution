package main

import "fmt"

func valid(n int, composite []bool, small []int) bool {
	rest := n / 2
	divisors := []int{1}
	for _, p := range small {
		if p*p > rest {
			break
		}
		if rest%p != 0 {
			continue
		}
		rest /= p
		if rest%p == 0 || composite[(p+n/p)/2] {
			return false
		}
		for _, d := range divisors {
			divisors = append(divisors, d*p)
		}
		// The odd sieve can recognize the last prime factor immediately.
		if !composite[rest/2] {
			break
		}
	}
	if rest > 1 {
		for _, d := range divisors {
			divisors = append(divisors, d*rest)
		}
	}
	// Every divisor pair has exactly one odd member.
	for _, d := range divisors {
		if composite[(d+n/d)/2] {
			return false
		}
	}
	return true
}
func solve(limit int) int64 {
	// Index i represents the odd number 2*i+1.
	composite := make([]bool, limit/2+1)
	var small []int
	for p := 3; p*p <= limit+1; p += 2 {
		if composite[p/2] {
			continue
		}
		small = append(small, p)
		for j := p * p / 2; j <= limit/2; j += p {
			composite[j] = true
		}
	}
	total := int64(1)
	for m := 1; m <= limit/2; m += 2 {
		if composite[m] || composite[m/2+1] {
			continue
		}
		// For prime m, divisors 1 and 2 cover both factor pairs.
		if m == 1 || !composite[m/2] || valid(2*m, composite, small) {
			total += int64(2 * m)
		}
	}
	return total
}
func main() { fmt.Println(solve(100000000)) }
