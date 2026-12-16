package main

import "fmt"

func isPrime(n int) bool {
	for d := 2; d*d <= n; d++ {
		if n%d == 0 {
			return false
		}
	}
	return true
}

func main() {
	const limit = 1000000
	product := 1
	// Each new prime p multiplies n/phi(n) by p/(p-1), largest for small p.
	for p := 2; p <= limit/product; p++ {
		if isPrime(p) {
			product *= p
		}
	}
	fmt.Println(product)
}
