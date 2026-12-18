package main

import "fmt"

func main() {
	ways := []int64{1}
	for row := 1; row <= 8; row++ {
		// Prepend the new leftmost colour as the least significant ternary digit.
		next := make([]int64, 3*len(ways))
		for i := range next {
			next[i] = ways[i/3]
		}
		ways = next
		for stride := 3; stride < len(ways); stride *= 3 {
			for start := 0; start < len(ways); start += 3 * stride {
				for offset := 0; offset < stride; offset++ {
					pos, left := start+offset, offset/(stride/3)
					old := [3]int64{ways[pos], ways[pos+stride], ways[pos+2*stride]}
					total := old[0] + old[1] + old[2]
					// Replace the upper neighbour by the new right neighbour.
					for right := 0; right < 3; right++ {
						if left == right {
							ways[pos+right*stride] = old[left] + total
						} else {
							ways[pos+right*stride] = old[left] + old[right]
						}
					}
				}
			}
		}
	}
	var total int64
	for _, value := range ways {
		total += value
	}
	fmt.Println(total)
}
