package main

import (
	"fmt"
	"math/big"
)

type search struct {
	a, best [7]int
	bestSum int
}

func (s *search) visit(i, start, total int, sums *big.Int) {
	if i == 7 {
		s.bestSum, s.best = total, s.a
		return
	}
	left := 7 - i
	for x := start; total+left*x+left*(left-1)/2 < s.bestSum; x++ {
		// Complete the prefix as cheaply as possible: x, x+1, ...
		for j := i; j < 7; j++ {
			s.a[j] = x + j - i
		}
		small, large := s.a[0], 0
		for k := 1; k <= i && k <= 3; k++ {
			small += s.a[k]
			large += s.a[7-k]
			if small <= large {
				return
			}
		}
		var shifted, overlap big.Int
		shifted.Lsh(sums, uint(x))
		if overlap.And(sums, &shifted).Sign() == 0 {
			s.visit(i+1, x+1, total+x, shifted.Or(sums, &shifted))
		}
	}
}

func main() {
	// The six-element optimum has sum 115 and middle element 20.
	s := search{bestSum: 115 + 7*20 + 1}
	s.visit(0, 1, 0, big.NewInt(1))
	for _, x := range s.best {
		fmt.Print(x)
	}
	fmt.Println()
}
