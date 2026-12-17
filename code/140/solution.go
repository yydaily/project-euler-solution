package main

import "fmt"

func main() {
	// The two sequences alternate, with denominators b^2 - ab - a^2 of 11 and 1.
	var a, b, c, d int64 = 2, 5, 1, 2
	var total int64
	for pair := 0; pair < 15; pair++ {
		total += a * (b + 3*a) / 11
		total += c * (d + 3*c)
		a, b = a+b, a+2*b
		c, d = c+d, c+2*d
	}
	fmt.Println(total)
}
