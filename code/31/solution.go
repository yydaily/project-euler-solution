package main

import "fmt"

func main() {
	const target = 200
	coins := []int{1, 2, 5, 10, 20, 50, 100, 200}
	var ways [target + 1]int
	ways[0] = 1

	// Count each combination once by processing denominations in order. Ascending amounts allow reuse.
	for _, coin := range coins {
		for amount := coin; amount <= target; amount++ {
			ways[amount] += ways[amount-coin]
		}
	}

	fmt.Println(ways[target])
}
