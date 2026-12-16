package main

import "fmt"

func reaches89(value int) bool {
	for value != 1 && value != 89 {
		sum := 0
		for value > 0 {
			digit := value % 10
			sum += digit * digit
			value /= 10
		}
		value = sum
	}
	return value == 89
}

func main() {
	const digits = 7
	// Leading zeros contribute nothing, so every start has one representation.
	ways := []int{1}
	for i := 0; i < digits; i++ {
		next := make([]int, len(ways)+81)
		for s, count := range ways {
			for d := 0; d <= 9; d++ {
				next[s+d*d] += count
			}
		}
		ways = next
	}

	total := 0
	for s := 1; s < len(ways); s++ {
		if reaches89(s) {
			total += ways[s]
		}
	}
	fmt.Println(total)
}
