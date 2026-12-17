package main

import "fmt"

func main() {
	// At index k the pair is (F[2k], F[2k+1]).
	var a, b int64 = 1, 2
	for k := 1; k < 15; k++ {
		a, b = a+b, a+2*b
	}
	fmt.Println(a * b)
}
