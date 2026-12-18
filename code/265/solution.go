package main

import "fmt"

func visit(word, seen uint64, remaining int) uint64 {
	if remaining == 0 {
		// The last four bits must match the initial zero prefix.
		if word&15 != 0 {
			return 0
		}
		return word >> 4
	}
	var total uint64
	for bit := uint64(0); bit <= 1; bit++ {
		child := word<<1 | bit
		flag := uint64(1) << (child & 31)
		if seen&flag == 0 {
			total += visit(child, seen|flag, remaining-1)
		}
	}
	return total
}

func main() { fmt.Println(visit(0, 1, 31)) }
