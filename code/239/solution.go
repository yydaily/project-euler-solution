package main

import "fmt"

func main() {
	// Fix three of the 25 primes. Inclusion-exclusion forbids the other 22.
	term := float64(25*24*23/6) / (100 * 99 * 98)
	probability := term
	for j := 0; j < 22; j++ {
		term *= -float64(22-j) / float64((j+1)*(97-j))
		probability += term
	}
	fmt.Printf("%.12f\n", probability)
}
