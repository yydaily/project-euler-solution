package main

import "fmt"

func main() {
	const mod = 1_000_000
	partitions := []int64{1} // p(0) = 1
	var positive, negative []int
	k, first, second := 1, 1, 2
	for n := 1; ; n++ {
		// Activate each offset once, as soon as p(n - offset) is defined.
		if n == first || n == second {
			if k%2 == 1 {
				positive = append(positive, n)
			} else {
				negative = append(negative, n)
			}
			if n == second {
				k++
				first = k * (3*k - 1) / 2
				second = first + k
			}
		}

		var total int64
		for _, offset := range positive {
			total += partitions[n-offset]
		}
		for _, offset := range negative {
			total -= partitions[n-offset]
		}
		residue := total % mod
		if residue == 0 {
			fmt.Println(n)
			return
		}
		if residue < 0 {
			residue += mod
		}
		partitions = append(partitions, residue)
	}
}
