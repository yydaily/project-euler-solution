package main

import "fmt"

func main() {
	const black, white = 60, 40
	var ways [black + 1][white + 1]int64
	ways[0][0] = 1
	// Process each nonempty group type once, allowing unlimited copies.
	for i := 0; i <= black; i++ {
		for j := 0; j <= white; j++ {
			if i == 0 && j == 0 {
				continue
			}
			for b := i; b <= black; b++ {
				for w := j; w <= white; w++ {
					ways[b][w] += ways[b-i][w-j]
				}
			}
		}
	}
	fmt.Println(ways[black][white])
}
