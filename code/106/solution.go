package main

import "fmt"

func choose(n, k int) int {
	result := 1
	for i := 1; i <= k; i++ {
		result = result * (n - i + 1) / i
	}
	return result
}

func main() {
	const n = 12
	total := 0
	for k := 2; 2*k <= n; k++ {
		splits := choose(2*k, k)
		// Remove the Catalan number of pairs ordered componentwise.
		total += choose(n, 2*k) * (splits/2 - splits/(k+1))
	}
	fmt.Println(total)
}
