package main

import "fmt"

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func main() {
	const limit = 100000000
	total := limit / 3 // Equilateral triangles.
	// 60 degrees: the common divisor is 1 or 3.
	for n := 2; n*n <= limit; n++ {
		for m := 1; m < n && n*(n+m) <= limit; m++ {
			p := n * (n + m)
			if (n-m)%3 != 0 {
				p *= 3
			}
			if p <= limit && gcd(m, n) == 1 {
				total += limit / p
			}
		}
	}
	for m := 2; 2*m*m <= limit; m++ {
		// 90 degrees: coprime parameters of opposite parity.
		for n := 1 + m%2; n < m; n += 2 {
			p := 2 * m * (m + n)
			if p > limit {
				break
			}
			if gcd(m, n) == 1 {
				total += limit / p
			}
		}
		// 120 degrees: choose the orientation with m-n not divisible by 3.
		for n := 1; n < m; n++ {
			p := (2*m + n) * (m + n)
			if p > limit {
				break
			}
			if (m-n)%3 != 0 && gcd(m, n) == 1 {
				total += limit / p
			}
		}
	}
	fmt.Println(total)
}
