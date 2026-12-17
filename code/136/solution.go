package main

import "fmt"

func main() {
	const limit = 50_000_000
	// Index i represents the odd number 2i + 1.
	composite := make([]bool, limit/2)
	for p := 3; p*p < limit; p += 2 {
		if !composite[p/2] {
			for i := p * p / 2; i < limit/2; i += p {
				composite[i] = true
			}
		}
	}

	count := 2 // 4 and 16
	for p := 3; p < limit; p += 2 {
		if composite[p/2] {
			continue
		}
		if p%4 == 3 {
			count++
		}
		if 4*p < limit {
			count++
		}
		if 16*p < limit {
			count++
		}
	}
	fmt.Println(count)
}
