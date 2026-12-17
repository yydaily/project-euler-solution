package main

import "fmt"

func main() {
	const limit = 100_000
	rad := make([]int, limit+1)
	for n := 1; n <= limit; n++ {
		rad[n] = 1
	}
	for p := 2; p <= limit; p++ {
		if rad[p] == 1 {
			for n := p; n <= limit; n += p {
				rad[n] *= p
			}
		}
	}

	count := make([]int, limit+1)
	for n := 1; n <= limit; n++ {
		count[rad[n]]++
	}

	// Skip whole groups, then resolve ties in increasing order of n.
	rank, value := 10_000, 1
	for rank > count[value] {
		rank -= count[value]
		value++
	}
	for n := 1; n <= limit; n++ {
		if rad[n] == value {
			rank--
			if rank == 0 {
				fmt.Println(n)
				return
			}
		}
	}
}
