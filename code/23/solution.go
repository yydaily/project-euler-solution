package main

import "fmt"

func main() {
	const limit = 28123
	divisorSums := make([]int, limit+1)
	for d := 1; 2*d <= limit; d++ {
		for multiple := 2 * d; multiple <= limit; multiple += d {
			divisorSums[multiple] += d
		}
	}

	var abundant []int
	for n := 1; n <= limit; n++ {
		if divisorSums[n] > n {
			abundant = append(abundant, n)
		}
	}

	// The list is sorted. Keep one order per pair, including equal terms.
	canBeSum := make([]bool, limit+1)
	for _, a := range abundant {
		for _, b := range abundant {
			if b > a || a+b > limit {
				break
			}
			canBeSum[a+b] = true
		}
	}

	total := 0
	for n := 1; n <= limit; n++ {
		if !canBeSum[n] {
			total += n
		}
	}
	fmt.Println(total)
}
