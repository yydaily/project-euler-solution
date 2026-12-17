package main

import "fmt"

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func main() {
	const n = 50
	total := 3 * n * n // Right angle at the origin or on one of the axes.
	for x := 1; x <= n; x++ {
		for y := 1; y <= n; y++ {
			g := gcd(x, y)
			dx, dy := y/g, x/g
			// Count steps to the upper left. Reflection covers the lower right.
			total += 2 * min(x/dx, (n-y)/dy)
		}
	}
	fmt.Println(total)
}
