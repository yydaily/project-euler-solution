package main

import "fmt"

// Adjacent fractions with denominators b,d have midpoint denominator 2*b*d.
const bound = 100000000 / 2

func subtree(b, d int64) int64 {
	// b < d. Count the entire chain (b, d + k*b) in one step.
	total := (bound/b-d)/b + 1
	for d*(b+d) <= bound {
		total += subtree(d, b+d)
		d += b
	}
	return total
}

func main() {
	// Pairs (0/1, 1/d) give 1/(2*d), which must be strictly below 1/100.
	total := int64(bound - 50)
	for k := int64(100); k*(k+1) <= bound; k++ {
		total += subtree(k, k+1)
	}
	fmt.Println(total)
}
