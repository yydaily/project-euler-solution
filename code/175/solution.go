package main

import "fmt"

func main() {
	p, q := 123456789, 987654321
	var lengths []int
	// Undo each maximal run of equal bits, from right to left.
	for q > 0 {
		if p > q {
			zeros := (p - 1) / q
			lengths = append(lengths, zeros)
			p -= zeros * q
		} else {
			lengths = append(lengths, q/p)
			q %= p
		}
	}
	for i := len(lengths) - 1; i >= 0; i-- {
		if i < len(lengths)-1 {
			fmt.Print(",")
		}
		fmt.Print(lengths[i])
	}
	fmt.Println()
}
