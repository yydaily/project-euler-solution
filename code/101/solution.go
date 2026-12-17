package main

import "fmt"

func main() {
	const degree = 10
	var last [degree]int64
	var total int64
	for k := 1; k <= degree; k++ {
		value := int64(1)
		for i := 0; i < degree; i++ {
			value = 1 - int64(k)*value
		}

		// The next prediction is the sum of the updated right edge.
		var prediction int64
		for j := 0; j < k; j++ {
			prediction += value
			last[j], value = value, value-last[j]
		}
		total += prediction
	}
	fmt.Println(total)
}
