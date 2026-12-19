package main

import "fmt"

func main() {
	n, m := 1e10, 4000.0
	delta := (2 - 1/n) / n
	// Integrate the first three terms of (x^2 - delta)^m.
	integral := 1/(2*m+1) - m*delta/(2*m-1) +
		m*(m-1)*delta*delta/(2*(2*m-3))
	expected := n/2 + n/2*integral
	fmt.Printf("%.2f\n", expected)
}
