package main

import "fmt"

func solve(limit int) int64 {
	// Index i represents 2*i + 1.
	composite := make([]bool, limit/2)
	for p := 3; p*p < limit; p += 2 {
		if !composite[p/2] {
			for i := p * p / 2; i < limit/2; i += p {
				composite[i] = true
			}
		}
	}
	var total int64
	for p := 5; p < limit; p += 2 {
		if composite[p/2] {
			continue
		}
		// 8*S(p) = k*p - 3, with k = 3*p mod 8.
		total += int64(((3*p%8)*p - 3) / 8)
	}
	return total
}

func main() { fmt.Println(solve(100_000_000)) }
