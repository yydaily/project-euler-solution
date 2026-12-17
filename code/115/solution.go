package main

import "fmt"

func main() {
	const minimum, limit = 50, 1_000_000
	var recent [minimum]int64
	for i := range recent {
		recent[i] = 1
	}
	ways, red := int64(1), int64(1)
	for n := minimum; ; n++ {
		ways += red
		if ways > limit {
			fmt.Println(n)
			return
		}
		// Read F(n - minimum) before replacing it with F(n).
		red += recent[n%minimum]
		recent[n%minimum] = ways
	}
}
