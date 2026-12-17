package main

import "fmt"

func main() {
	const limit = 250_000
	const threshold = 10_000_000_000
	composite := make([]bool, limit+1)
	n := 0
	for p := 2; p <= limit; p++ {
		if composite[p] {
			continue
		}
		n++
		// For even n the remainder is 2. For odd n reduce 2n modulo p first.
		if n%2 == 1 && int64(2*n%p)*int64(p) > threshold {
			fmt.Println(n)
			return
		}
		if p <= limit/p {
			for j := p * p; j <= limit; j += p {
				composite[j] = true
			}
		}
	}
	panic("Increase the sieve limit")
}
