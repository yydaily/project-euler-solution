package main

import "fmt"

func main() {
	remaining := int64(1_000_000_000 - 1)
	var total int64
	// Number of nodes of cost d in the infinite binary tree.
	ways := []int64{1}
	for d := 0; remaining > 0; d++ {
		if d > 0 {
			count := ways[d-1]
			if d >= 4 {
				count += ways[d-4]
			}
			ways = append(ways, count)
		}
		take := min(remaining, ways[d])
		total += take * int64(d+5)
		remaining -= take
	}
	fmt.Println(total)
}
