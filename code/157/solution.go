package main

import "fmt"

func divisorCount(value int64) int {
	result := 1
	for p := int64(2); p*p <= value; {
		exponent := 0
		for value%p == 0 {
			value /= p
			exponent++
		}
		result *= exponent + 1
		if p == 2 {
			p = 3
		} else {
			p += 2
		}
	}
	if value > 1 {
		result *= 2
	}
	return result
}

func main() {
	total := 0
	scale := int64(1)
	for n := 1; n <= 9; n++ {
		scale *= 10
		two := int64(1)
		for i := 0; i <= n; i++ {
			five := int64(1)
			for j := 0; j <= n; j++ {
				rest := scale / (two * five)
				// Coprime parts are {1, 2^i * 5^j} or {2^i, 5^j}.
				total += divisorCount(rest * (1 + two*five))
				if i > 0 && j > 0 {
					total += divisorCount(rest * (two + five))
				}
				five *= 5
			}
			two *= 2
		}
	}
	fmt.Println(total)
}
