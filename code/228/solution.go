package main

import "fmt"

func sides(first, last int) int {
	phi := make([]int, last+1)
	for i := range phi {
		phi[i] = i
	}
	for p := 2; p <= last; p++ {
		if phi[p] != p {
			continue
		}
		for j := p; j <= last; j += p {
			phi[j] -= phi[j] / p
		}
	}
	total := 0
	for d := 1; d <= last; d++ {
		// A reduced denominator contributes once if it divides some polygon size.
		if last/d > (first-1)/d {
			total += phi[d]
		}
	}
	return total
}

func main() { fmt.Println(sides(1864, 1909)) }
