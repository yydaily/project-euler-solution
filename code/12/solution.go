package main

import "fmt"

func divisorCount(n int) int {
	count := 0
	for d := 1; d*d <= n; d++ {
		if n%d == 0 {
			count += 2
			if d*d == n {
				count--
			}
		}
	}
	return count
}

func main() {
	for n := 1; ; n++ {
		a, b := n, n+1
		if a%2 == 0 {
			a /= 2
		} else {
			b /= 2
		}

		// The two factors are coprime, so their divisor counts multiply.
		if divisorCount(a)*divisorCount(b) > 500 {
			fmt.Println(a * b)
			return
		}
	}
}
