package main

import "fmt"

var factorial = [...]int{1, 1, 2, 6, 24, 120, 720, 5040, 40320, 362880}

// Seed every member of the three nontrivial cycles given in the problem.
var lengths = map[int]int{
	169: 3, 363601: 3, 1454: 3,
	871: 2, 45361: 2, 872: 2, 45362: 2,
}

func chainLength(value int) int {
	if length, ok := lengths[value]; ok {
		return length
	}

	sum := 0
	for n := value; n > 0; n /= 10 {
		sum += factorial[n%10]
	}
	length := 1
	if sum != value {
		length += chainLength(sum)
	}
	lengths[value] = length
	return length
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
