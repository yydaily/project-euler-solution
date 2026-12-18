package main

import "fmt"

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func main() {
	const phi = (1009 - 1) * (3643 - 1)
	var total int64
	// For these primes the minimum requires e = 3 (mod 4).
	for e := 3; e < phi; e += 4 {
		if gcd(e, phi) == 1 && gcd(e-1, phi) == 2 {
			total += int64(e)
		}
	}
	fmt.Println(total)
}
