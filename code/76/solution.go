package main

import "fmt"

func main() {
	const target = 100
	var ways [target + 1]int64
	ways[0] = 1
	// Exclude the single-part partition [target].
	for part := 1; part < target; part++ {
		for sum := part; sum <= target; sum++ {
			ways[sum] += ways[sum-part]
		}
	}
	fmt.Println(ways[target])
}
