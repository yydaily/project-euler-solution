package main

import "fmt"

var factorial = [...]int{1, 1, 2, 6, 24, 120, 720, 5040, 40320, 362880}

func chainLength(value int) int {
	seen := make(map[int]bool)
	for !seen[value] {
		seen[value] = true
		sum := 0
		for ; value > 0; value /= 10 {
			sum += factorial[value%10]
		}
		value = sum
	}
	return len(seen)
}

func main() {
	// Group six-digit strings by their first factorial sum. Ignore leading zeros.
	ways := map[int]int{0: 1}
	for pos := 0; pos < 6; pos++ {
		next := make(map[int]int)
		for sum, count := range ways {
			for digit, added := range factorial {
				if sum == 0 && digit == 0 {
					added = 0
				}
				next[sum+added] += count
			}
		}
		ways = next
	}

	// The only cycles have length at most 3, so a 60-term chain starts off-cycle.
	answer := 0
	for sum, count := range ways {
		if sum != 0 && chainLength(sum) == 59 {
			answer += count
		}
	}
	fmt.Println(answer)
}
