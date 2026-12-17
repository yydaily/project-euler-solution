package main

import "fmt"

func main() {
	const minimum, length = 3, 50
	var recent [minimum]int64
	for i := range recent {
		recent[i] = 1
	}
	ways, red := int64(1), int64(1)
	for n := minimum; n <= length; n++ {
		ways += red
		// Add endings with a new minimum-length block for the next row.
		red += recent[n%minimum]
		recent[n%minimum] = ways
	}
	fmt.Println(ways)
}
