package main

import "fmt"

func main() {
	primes := []int64{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43}
	roots := []int64{0}
	modulus := int64(1)
	for _, p := range primes {
		inverse := int64(1)
		for modulus*inverse%p != 1 {
			inverse++
		}
		var residues []int64
		for r := int64(1); r < p; r++ {
			if r*r*r%p == 1 {
				residues = append(residues, r)
			}
		}
		// Lift each existing root to the enlarged modulus.
		next := make([]int64, 0, len(roots)*len(residues))
		for _, x := range roots {
			for _, r := range residues {
				t := (r + p - x%p) * inverse % p
				next = append(next, x+t*modulus)
			}
		}
		roots = next
		modulus *= p
	}
	sum := int64(-1)
	for _, x := range roots {
		sum += x
	}
	fmt.Println(sum)
}
