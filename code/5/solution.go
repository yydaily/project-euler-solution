package main

import "fmt"

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func main() {
	const limit = 20
	// Every number in the lower half has a multiple in the upper half.
	ans := limit
	for i := limit - 1; i > limit/2; i-- {
		ans = ans / gcd(ans, i) * i
	}
	fmt.Println(ans)
}
