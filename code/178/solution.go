package main

import "fmt"

// Count step numbers confined to [low, high], with no leading zero.
func count(low, high int) int64 {
	var ways [10]int64
	for d := low; d <= high; d++ {
		if d != 0 {
			ways[d] = 1
		}
	}
	var total int64
	for length := 1; length <= 40; length++ {
		for _, value := range ways {
			total += value
		}
		var next [10]int64
		for d := low; d < high; d++ {
			next[d] += ways[d+1]
			next[d+1] += ways[d]
		}
		ways = next
	}
	return total
}

func main() {
	// Visiting 0 and 9 forces a visit to every digit in between.
	fmt.Println(count(0, 9) - count(1, 9) - count(0, 8) + count(1, 8))
}
