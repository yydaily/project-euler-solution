package main

import "fmt"

func main() {
	var best, choose int64 = 0, 1
	for n := int64(1); n <= 26; n++ {
		choose = choose * (27 - n) / n
		// Split into two decreasing runs, excluding all n+1 decreasing cuts.
		ways := (int64(1) << n) - n - 1
		if count := choose * ways; count > best {
			best = count
		}
	}
	fmt.Println(best)
}
