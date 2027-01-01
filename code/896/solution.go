package main

import (
	"fmt"
)

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func match(masks []int64, used int64) bool {
	if len(masks) == 0 {
		return true
	}
	for free := masks[0] &^ used; free != 0; free &= free - 1 {
		if match(masks[1:], used|(free&-free)) {
			return true
		}
	}
	return false
}

func solve() int64 {
	var options [37][36]int64
	var group [36][37]int64
	for d := 1; d <= 36; d++ {
		for r := 0; r < 36; r++ {
			for j := 0; j < 36; j++ {
				if r < d && (r+j)%d == 0 {
					options[d][r] |= 1 << j
				}
				if gcd(r+j, 36) == gcd(d, 36) {
					group[r][d] |= 1 << j
				}
			}
		}
	}
	var starts []int64
	for a := int64(1); a <= 36; a++ {
		starts = append(starts, a)
	}
	modulus := int64(36)
	for _, factor := range []int64{8, 3, 5, 7, 11, 13, 17, 5, 19, 23, 29, 31} {
		var divisors []int
		for d := 36; d > 0; d-- {
			if modulus*factor%int64(d) == 0 && 36%d != 0 {
				divisors = append(divisors, d)
			}
		}
		var accepted []int64
		masks := make([]int64, len(divisors))
		// Increasing shifts preserve the order of the representatives.
		for shift := int64(0); shift < factor; shift++ {
			for _, base := range starts {
				a := base + shift*modulus
				r := base % 36
				ok := true
				for i, d := range divisors {
					masks[i] = options[d][a%int64(d)] & group[r][d]
					if masks[i] == 0 {
						ok = false
						break
					}
				}
				if ok && match(masks, 0) {
					accepted = append(accepted, a)
					if len(divisors) == 27 && len(accepted) == 36 {
						return a
					}
				}
			}
		}
		starts = accepted
		modulus *= factor
	}
	return starts[35]
}

func main() {
	fmt.Println(solve())
}
