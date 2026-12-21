package main

import (
	"fmt"
)

func solve(a, b int) string {
	area := 1.0
	for k := 1; k <= a*b; k++ {
		area *= float64(1+(k-1)%a) / float64(k)
		area *= float64(1+(k-1)%b) / float64(k)
	}
	return fmt.Sprintf("%.10e", area)
}

func main() {
	fmt.Println(solve(5, 8))
}
