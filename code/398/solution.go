package main

import "fmt"

func tail(n, m, shift int) float64 {
	if n-shift < m {
		return 0
	}
	ratio := 1.
	for i := 1; i < m; i++ {
		ratio *= float64(n-i-shift) / float64(n-i)
	}
	return ratio
}

func expected(n, m int) float64 {
	sum, correction := 0., 0.
	for t := 0; t <= (n-m)/(m-1); t++ {
		a := tail(n, m, (m-1)*t)
		b := tail(n, m, m*t)
		term := (a + (float64(m)-1)*(a-b)) - correction
		next := sum + term
		correction = (next - sum) - term
		sum = next
	}
	return sum
}

func main() { fmt.Printf("%.5f\n", expected(10_000_000, 100)) }
