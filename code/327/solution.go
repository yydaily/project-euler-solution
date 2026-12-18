package main

import "fmt"

func cards(capacity int64, rooms int) int64 {
	need := int64(1) // Last door to the exit.
	for i := 0; i < rooms; i++ {
		trips := (need - 2) / (capacity - 2)
		if need == 1 {
			trips = 0
		}
		need += 2*trips + 1
	}
	return need
}

func main() {
	var total int64
	for c := int64(3); c <= 40; c++ {
		total += cards(c, 30)
	}
	fmt.Println(total)
}
