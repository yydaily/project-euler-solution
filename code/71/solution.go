package main

import "fmt"

func main() {
	const limit = 1000000
	// 3d - 7n = 1 gives (n, d) = (2 + 3k, 5 + 7k).
	k := (limit - 5) / 7
	fmt.Println(2 + 3*k)
}
