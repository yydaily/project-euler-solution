package main

import "fmt"

func main() {
	const n int64 = 100
	total := n * (n + 1) / 2
	sumOfSquares := total * (2*n + 1) / 3
	fmt.Println(total*total - sumOfSquares)
}
