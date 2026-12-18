package main

import "fmt"

func verify(modulus, divisor int) {
	square := make([]bool, modulus)
	for k := 0; k < modulus; k++ {
		square[k*k%modulus] = true
	}
	for m := 0; m < modulus; m++ {
		for n := 0; n < modulus; n++ {
			if !square[(m*m+n*n)%modulus] {
				continue
			}
			area := m * n * (m*m - n*n)
			if area%divisor != 0 {
				panic("Unexpected residue")
			}
		}
	}
}

func main() {
	// These exhaust all residue classes, regardless of the hypotenuse bound.
	verify(8, 4)
	verify(3, 3)
	verify(7, 7)
	// Every admissible area is divisible by lcm(6,28) = 84.
	fmt.Println(0)
}
