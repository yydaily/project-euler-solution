package main

import "fmt"

func main() {
	sumOfEven := 0
	// Every third Fibonacci number is even: F(n+6) = 4*F(n+3) + F(n).
	previous, even := 0, 2
	for even <= 4000000 {
		sumOfEven += even
		previous, even = even, 4*even+previous
	}
	fmt.Printf("%d\n", sumOfEven)
}
