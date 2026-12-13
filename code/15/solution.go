package main

import "fmt"

func main() {
	const n = 20
	// Choose n of the 2*n moves to go right.
	paths := int64(1)
	for i := int64(1); i <= n; i++ {
		paths = paths * (n + i) / i // C(n + i, i)
	}
	fmt.Println(paths)
}
