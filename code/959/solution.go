package main

import (
	"fmt"
)

func solve(a, b int) float64 {
	if a == b {
		return 0
	}
	s := a + b
	term, visits := 1.0, 1.0
	for k := 0; k < 240; k++ {
		for i := 1; i <= a; i++ {
			term *= float64(s*k+i) / float64(2*(a*k+i))
		}
		for i := 1; i <= b; i++ {
			term *= float64(s*k+a+i) / float64(2*(b*k+i))
		}
		visits += term
	}
	return 1 / visits
}

func main() {
	fmt.Printf("%.9f\n", solve(89, 97))
}
