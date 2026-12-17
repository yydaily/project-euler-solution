package main

import "fmt"

func singleColor(length, tile int) int64 {
	recent := make([]int64, tile)
	for i := range recent {
		recent[i] = 1
	}
	ways := int64(1)
	for n := tile; n <= length; n++ {
		ways += recent[n%tile]
		recent[n%tile] = ways
	}
	return ways - 1 // Exclude the all-grey row.
}

func main() {
	fmt.Println(singleColor(50, 2) + singleColor(50, 3) + singleColor(50, 4))
}
