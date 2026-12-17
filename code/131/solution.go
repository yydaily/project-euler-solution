package main

import "fmt"

func isPrime(n int) bool {
	if n%2 == 0 {
		return n == 2
	}
	for d := 3; d*d <= n; d += 2 {
		if n%d == 0 {
			return false
		}
	}
	return n > 1
}

func main() {
	count := 0
	for k := 1; ; k++ {
		p := 3*k*(k+1) + 1 // (k+1)^3 - k^3
		if p >= 1_000_000 {
			break
		}
		if isPrime(p) {
			count++
		}
	}
	fmt.Println(count)
}
