package main

import "fmt"

func main() {
	const bound = 1000000 / 4
	ways := make([]byte, bound+1)
	for a := 1; a*(a+1) <= bound; a++ {
		// Each pair a < b gives one frame with 4*a*b tiles.
		for product := a * (a + 1); product <= bound; product += a {
			if ways[product] < 11 {
				ways[product]++
			}
		}
	}
	total := 0
	for _, count := range ways {
		if 1 <= count && count <= 10 {
			total++
		}
	}
	fmt.Println(total)
}
