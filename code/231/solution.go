package main

import "fmt"

func factorSum(n, k int64) int64 {
	// Index i represents the odd number 2*i + 1.
	composite := make([]bool, (n+1)/2)
	for p := int64(3); p*p <= n; p += 2 {
		if composite[p/2] {
			continue
		}
		for j := p * p; j <= n; j += 2 * p {
			composite[j/2] = true
		}
	}
	contribution := func(p int64) int64 {
		var sum int64
		for power := p; power <= n; power *= p {
			sum += p * (n/power - k/power - (n-k)/power)
		}
		return sum
	}
	total := contribution(2)
	for p := int64(3); p <= n; p += 2 {
		if !composite[p/2] {
			total += contribution(p)
		}
	}
	return total
}

func main() { fmt.Println(factorSum(20_000_000, 15_000_000)) }
